use laravel::auth::Auth;
use laravel::config::Section;
use laravel::inertia::{self, HttpResponse, Inertia};
use laravel::prelude::*;

use crate::config::services::KeycloakConfig;
use crate::http::handlers::dashboard;
use crate::models::User;
use crate::services::keycloak;

#[laravel::query]
pub struct CallbackQuery {
    pub code: Option<String>,
    pub state: Option<String>,
    pub error: Option<String>,
    pub error_description: Option<String>,
}

pub async fn redirect(
    config: Section<KeycloakConfig>,
    session: Session,
) -> laravel::Result<HttpResponse> {
    let url = keycloak::build_authorize_url(&config, &session)?;

    inertia::location(url)
}

pub async fn callback(
    config: Section<KeycloakConfig>,
    session: Session,
    auth: Auth<User>,
    Query(query): Query<CallbackQuery>,
) -> laravel::Result<Redirect> {
    let profile = match keycloak::complete_callback(
        &config,
        &session,
        query.code.as_deref(),
        query.state.as_deref(),
        query.error.as_deref(),
        query.error_description.as_deref(),
    )
    .await
    {
        Ok(profile) => profile,
        Err(error) => {
            tracing::warn!(%error, "Keycloak callback failed");
            return Ok(Redirect::to("/").with("error", error.user_message()));
        }
    };

    let user = match keycloak::find_or_sync_user(&profile).await {
        Ok(user) => user,
        Err(keycloak::SyncUserError::EmailConflict) => {
            tracing::warn!("Keycloak account linking rejected due to email conflict");
            return Ok(Redirect::to("/").with(
                "error",
                keycloak::SyncUserError::EmailConflict.to_string(),
            ));
        }
        Err(keycloak::SyncUserError::Database(error)) => return Err(error),
    };
    auth.login(&user).remember(true).await?;

    Ok(Redirect::intended(dashboard::show, ()))
}

pub async fn logout(auth: Auth<User>, inertia: Inertia) -> laravel::Result<Redirect> {
    auth.logout().await?;
    inertia.clear_history();

    Ok(Redirect::to("/").with("status", "Signed out"))
}
