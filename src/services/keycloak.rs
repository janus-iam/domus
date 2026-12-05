use base64::Engine as _;
use base64::engine::general_purpose::URL_SAFE_NO_PAD;
use laravel::http::client;
use laravel::model::{create, update};
use laravel::prelude::*;
use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use subtle::ConstantTimeEq;
use url::Url;

use crate::config::services::KeycloakConfig;
use crate::models::User;

const PENDING_SESSION_KEY: &str = "auth.keycloak.pending";
const DEFAULT_SCOPES: &str = "openid profile email address microprofile-jwt phone picture plain_email";

#[derive(Debug, Clone, Serialize, Deserialize)]
struct PendingLogin {
    state: String,
    verifier: String,
    callback_url: String,
}

#[derive(Debug, Deserialize)]
struct TokenResponse {
    access_token: String,
    #[serde(default)]
    id_token: Option<String>,
}

#[derive(Debug, Clone)]
pub struct KeycloakProfile {
    pub sub: String,
    pub name: String,
    pub email: Option<String>,
    pub email_verified: bool,
    pub picture: Option<String>,
    pub plain_email: Option<String>,
    pub hash: Option<String>,
}

#[derive(Debug, thiserror::Error)]
pub enum KeycloakError {
    #[error("Keycloak sign-in was cancelled or denied: {0}")]
    ProviderError(String),
    #[error("Missing or invalid OAuth state. Please try signing in again.")]
    InvalidState,
    #[error("Missing authorization code in Keycloak callback.")]
    MissingCode,
    #[error("Keycloak token exchange failed: {0}")]
    TokenExchange(String),
    #[error("Keycloak userinfo request failed: {0}")]
    UserInfo(String),
    #[error("Keycloak profile did not include a subject identifier (`sub`).")]
    MissingSubject,
    #[error("Invalid Keycloak issuer URL: {0}")]
    InvalidUrl(String),
}

impl KeycloakError {
    pub fn user_message(&self) -> &'static str {
        match self {
            Self::ProviderError(_) => "Keycloak sign-in was cancelled or denied.",
            Self::InvalidState => "Missing or invalid OAuth state. Please try signing in again.",
            Self::MissingCode => "Missing authorization code in Keycloak callback.",
            Self::TokenExchange(_)
            | Self::UserInfo(_)
            | Self::MissingSubject
            | Self::InvalidUrl(_) => "Keycloak sign-in failed. Please try again.",
        }
    }
}

#[derive(Debug, thiserror::Error)]
pub enum SyncUserError {
    #[error("Unable to link this account. Verify your email address in Keycloak and try again.")]
    EmailConflict,
    #[error("{0}")]
    Database(laravel::Error),
}

impl From<laravel::Error> for SyncUserError {
    fn from(error: laravel::Error) -> Self {
        Self::Database(error)
    }
}

pub fn build_authorize_url(config: &KeycloakConfig, session: &Session) -> Result<String, KeycloakError> {
    let state = laravel::str::random(40);
    let verifier = laravel::str::random(64);
    let challenge = URL_SAFE_NO_PAD.encode(Sha256::digest(verifier.as_bytes()));
    let callback_url = resolve_callback_url(config);

    session.put(
        PENDING_SESSION_KEY,
        PendingLogin {
            state: state.clone(),
            verifier,
            callback_url: callback_url.clone(),
        },
    );

    let endpoint = format!("{}/protocol/openid-connect/auth", config.trimmed_issuer());
    let mut url = Url::parse(&endpoint).map_err(|error| KeycloakError::InvalidUrl(error.to_string()))?;

    url.query_pairs_mut()
        .append_pair("client_id", &config.client_id)
        .append_pair("redirect_uri", &callback_url)
        .append_pair("response_type", "code")
        .append_pair("scope", DEFAULT_SCOPES)
        .append_pair("state", &state)
        .append_pair("code_challenge", &challenge)
        .append_pair("code_challenge_method", "S256");

    Ok(url.to_string())
}

pub async fn complete_callback(
    config: &KeycloakConfig,
    session: &Session,
    code: Option<&str>,
    state: Option<&str>,
    error: Option<&str>,
    error_description: Option<&str>,
) -> Result<KeycloakProfile, KeycloakError> {
    let pending: Option<PendingLogin> = session.pull(PENDING_SESSION_KEY);

    if let Some(err) = error {
        let detail = error_description.unwrap_or(err);
        return Err(KeycloakError::ProviderError(detail.to_owned()));
    }

    let pending = pending.ok_or(KeycloakError::InvalidState)?;
    let incoming_state = state.ok_or(KeycloakError::InvalidState)?;

    let matches: bool = incoming_state.as_bytes().ct_eq(pending.state.as_bytes()).into();
    if !matches {
        return Err(KeycloakError::InvalidState);
    }

    let code = code.filter(|value| !value.is_empty()).ok_or(KeycloakError::MissingCode)?;

    let tokens = exchange_code(config, &pending, code).await?;
    fetch_userinfo(config, &tokens).await
}

pub async fn find_or_sync_user(profile: &KeycloakProfile) -> Result<User, SyncUserError> {
    if let Some(mut existing) = User::first_where(User::keycloak_id.eq(&profile.sub)).await? {
        let next_email = match profile.email.as_deref() {
            Some(email) if email != existing.email => {
                if User::first_where(User::email.eq(email)).await?.is_some() {
                    tracing::warn!(
                        user_id = existing.id,
                        "Skipping Keycloak email sync because the email is already in use by another account"
                    );
                    existing.email.clone()
                } else {
                    email.to_owned()
                }
            }
            Some(email) => email.to_owned(),
            None => existing.email.clone(),
        };
        let next_image = profile.picture.clone().or_else(|| existing.image.clone());
        let next_plain_email = profile.plain_email.clone().or_else(|| existing.plain_email.clone());
        let next_hash = profile.hash.clone().or_else(|| existing.hash.clone());
        let next_verified_at = if profile.email_verified && existing.email_verified_at.is_none() {
            Some(laravel::now().into())
        } else {
            existing.email_verified_at
        };

        update!(existing {
            name: profile.name.clone(),
            email: next_email,
            email_verified_at: next_verified_at,
            image: next_image,
            plain_email: next_plain_email,
            hash: next_hash,
        })
        .await?;

        return Ok(existing);
    }

    if let Some(email) = profile.email.as_deref()
        && let Some(mut existing) = User::first_where(User::email.eq(email)).await?
    {
        if !profile.email_verified || existing.keycloak_id.is_some() {
            return Err(SyncUserError::EmailConflict);
        }

        let next_image = profile.picture.clone().or_else(|| existing.image.clone());
        let next_plain_email = profile.plain_email.clone().or_else(|| existing.plain_email.clone());
        let next_hash = profile.hash.clone().or_else(|| existing.hash.clone());
        let next_verified_at = existing
            .email_verified_at
            .or_else(|| Some(laravel::now().into()));

        update!(existing {
            name: profile.name.clone(),
            email_verified_at: next_verified_at,
            image: next_image,
            plain_email: next_plain_email,
            hash: next_hash,
            keycloak_id: Some(profile.sub.clone()),
        })
        .await?;

        return Ok(existing);
    }

    let email = profile
        .email
        .clone()
        .unwrap_or_else(|| format!("{}@keycloak.local", profile.sub));
    let verified_at = profile.email_verified.then(laravel::now);

    let user = create!(User {
        name: profile.name.clone(),
        email: email,
        email_verified_at: verified_at,
        image: profile.picture.clone(),
        plain_email: profile.plain_email.clone(),
        hash: profile.hash.clone(),
        keycloak_id: Some(profile.sub.clone()),
    })
    .await?;

    Ok(user)
}

fn resolve_callback_url(config: &KeycloakConfig) -> String {
    if config.redirect_uri.starts_with("http://") || config.redirect_uri.starts_with("https://") {
        config.redirect_uri.clone()
    } else {
        laravel::url::to(&config.redirect_uri)
    }
}

async fn exchange_code(
    config: &KeycloakConfig,
    pending: &PendingLogin,
    code: &str,
) -> Result<TokenResponse, KeycloakError> {
    let token_url = format!("{}/protocol/openid-connect/token", config.trimmed_issuer());

    let mut form: Vec<(&str, &str)> = vec![
        ("grant_type", "authorization_code"),
        ("code", code),
        ("redirect_uri", &pending.callback_url),
        ("client_id", &config.client_id),
        ("code_verifier", &pending.verifier),
    ];

    if let Some(secret) = config.non_empty_secret() {
        form.push(("client_secret", secret));
    }

    let response = client::post(&token_url)
        .accept_json()
        .form(form)
        .await
        .map_err(|error| KeycloakError::TokenExchange(error.to_string()))?;

    if !response.successful() {
        return Err(KeycloakError::TokenExchange(format!(
            "HTTP {}: {}",
            response.status().as_u16(),
            response.text()
        )));
    }

    response
        .json::<TokenResponse>()
        .map_err(|error| KeycloakError::TokenExchange(error.to_string()))
}

async fn fetch_userinfo(
    config: &KeycloakConfig,
    tokens: &TokenResponse,
) -> Result<KeycloakProfile, KeycloakError> {
    let userinfo_url = format!("{}/protocol/openid-connect/userinfo", config.trimmed_issuer());

    let response = client::get(&userinfo_url)
        .accept_json()
        .token(&tokens.access_token)
        .await
        .map_err(|error| KeycloakError::UserInfo(error.to_string()))?;

    if !response.successful() {
        return Err(KeycloakError::UserInfo(format!(
            "HTTP {}: {}",
            response.status().as_u16(),
            response.text()
        )));
    }

    let raw: serde_json::Value = response
        .json()
        .map_err(|error| KeycloakError::UserInfo(error.to_string()))?;

    let _ = &tokens.id_token;

    let sub = string_claim(&raw, "sub").ok_or(KeycloakError::MissingSubject)?;
    let email = string_claim(&raw, "email").or_else(|| string_claim(&raw, "plain_email"));
    let name = string_claim(&raw, "username")
        .or_else(|| string_claim(&raw, "preferred_username"))
        .or_else(|| string_claim(&raw, "name"))
        .or_else(|| email.clone())
        .unwrap_or_else(|| "Janus User".to_owned());

    Ok(KeycloakProfile {
        sub,
        name,
        email,
        email_verified: raw["email_verified"].as_bool().unwrap_or(false),
        picture: string_claim(&raw, "picture"),
        plain_email: string_claim(&raw, "plain_email"),
        hash: string_claim(&raw, "hash"),
    })
}

fn string_claim(raw: &serde_json::Value, key: &str) -> Option<String> {
    raw.get(key)
        .and_then(|value| value.as_str())
        .map(str::trim)
        .filter(|value| !value.is_empty())
        .map(str::to_owned)
}
