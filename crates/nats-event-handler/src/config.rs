use std::env;
use std::path::PathBuf;

use thiserror::Error;

use crate::kinds::{Kind, ParseKindError};

const DEFAULT_NATS_URL: &str = "nats://127.0.0.1:4222";

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum NatsAuth {
    None,
    Token(String),
    UserPass { user: String, pass: String },
    CredsFile(PathBuf),
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct WorkerConfig {
    pub kind: Kind,
    pub nats_url: String,
    pub auth: NatsAuth,
    pub stream: String,
    pub filter: String,
    pub consumer: String,
}

#[derive(Debug, Error, PartialEq, Eq)]
pub enum ConfigError {
    #[error(transparent)]
    Kind(#[from] ParseKindError),
    #[error("KIND is required (ALERTS_EVENT or ALERTS_ADMIN)")]
    MissingKind,
    #[error("NATS_USER and NATS_PASS must be set together")]
    UserPassMismatch,
    #[error("Only one NATS authentication method may be set (NATS_TOKEN, NATS_USER/NATS_PASS, or NATS_CREDS)")]
    MultipleAuthMethods,
}

impl WorkerConfig {
    pub fn from_env() -> Result<Self, ConfigError> {
        Self::from_lookup(|key| env::var(key).ok())
    }

    pub fn from_lookup(get: impl Fn(&str) -> Option<String>) -> Result<Self, ConfigError> {
        let kind = non_empty(&get, "KIND")
            .ok_or(ConfigError::MissingKind)?
            .parse::<Kind>()?;

        let nats_user = non_empty(&get, "NATS_USER");
        let nats_pass = non_empty(&get, "NATS_PASS");
        if nats_user.is_some() != nats_pass.is_some() {
            return Err(ConfigError::UserPassMismatch);
        }

        let nats_token = non_empty(&get, "NATS_TOKEN");
        let nats_creds = non_empty(&get, "NATS_CREDS").map(PathBuf::from);

        let auth = match (nats_token, nats_user.zip(nats_pass), nats_creds) {
            (None, None, None) => NatsAuth::None,
            (Some(token), None, None) => NatsAuth::Token(token),
            (None, Some((user, pass)), None) => NatsAuth::UserPass { user, pass },
            (None, None, Some(creds)) => NatsAuth::CredsFile(creds),
            _ => return Err(ConfigError::MultipleAuthMethods),
        };

        let defaults = kind.defaults();

        Ok(Self {
            kind,
            nats_url: non_empty(&get, "NATS_URL").unwrap_or_else(|| DEFAULT_NATS_URL.to_owned()),
            auth,
            stream: non_empty(&get, "NATS_STREAM").unwrap_or_else(|| defaults.stream.to_owned()),
            filter: non_empty(&get, "NATS_FILTER").unwrap_or_else(|| defaults.filter.to_owned()),
            consumer: non_empty(&get, "NATS_CONSUMER")
                .unwrap_or_else(|| defaults.consumer.to_owned()),
        })
    }
}

fn non_empty(get: &impl Fn(&str) -> Option<String>, key: &str) -> Option<String> {
    get(key).and_then(|value| {
        let trimmed = value.trim();
        if trimmed.is_empty() {
            None
        } else {
            Some(trimmed.to_owned())
        }
    })
}

#[cfg(test)]
mod tests {
    use std::collections::HashMap;

    use super::*;

    fn lookup(pairs: &[(&str, &str)]) -> impl Fn(&str) -> Option<String> {
        let map: HashMap<String, String> = pairs
            .iter()
            .map(|(k, v)| ((*k).to_owned(), (*v).to_owned()))
            .collect();
        move |key| map.get(key).cloned()
    }

    #[test]
    fn missing_or_blank_kind_is_rejected() {
        assert_eq!(
            WorkerConfig::from_lookup(lookup(&[])).unwrap_err(),
            ConfigError::MissingKind
        );
        assert_eq!(
            WorkerConfig::from_lookup(lookup(&[("KIND", "   ")])).unwrap_err(),
            ConfigError::MissingKind
        );
    }

    #[test]
    fn empty_env_vars_fall_back_to_defaults() {
        let cfg = WorkerConfig::from_lookup(lookup(&[
            ("KIND", "ALERTS_EVENT"),
            ("NATS_URL", ""),
            ("NATS_STREAM", "  "),
            ("NATS_FILTER", ""),
            ("NATS_CONSUMER", ""),
            ("NATS_USER", ""),
            ("NATS_PASS", ""),
            ("NATS_TOKEN", ""),
            ("NATS_CREDS", ""),
        ]))
        .expect("empty optional vars should use defaults");

        assert_eq!(cfg.kind, Kind::AlertsEvent);
        assert_eq!(cfg.nats_url, DEFAULT_NATS_URL);
        assert_eq!(cfg.auth, NatsAuth::None);
        assert_eq!(cfg.stream, "KEYCLOAK_ALERTS_EVENTS");
        assert_eq!(cfg.filter, "keycloak.alerts.event.>");
        assert_eq!(cfg.consumer, "domus-nats-event-handler-alerts-event");
    }

    #[test]
    fn overrides_and_auth_modes_work() {
        let cfg = WorkerConfig::from_lookup(lookup(&[
            ("KIND", "ALERTS_ADMIN"),
            ("NATS_URL", "tls://nats.internal:4222"),
            ("NATS_STREAM", "CUSTOM_STREAM"),
            ("NATS_FILTER", "custom.>"),
            ("NATS_CONSUMER", "custom-consumer"),
            ("NATS_USER", "worker"),
            ("NATS_PASS", "secret"),
        ]))
        .expect("valid user/pass config");

        assert_eq!(cfg.kind, Kind::AlertsAdmin);
        assert_eq!(cfg.nats_url, "tls://nats.internal:4222");
        assert_eq!(
            cfg.auth,
            NatsAuth::UserPass {
                user: "worker".to_owned(),
                pass: "secret".to_owned(),
            }
        );
        assert_eq!(cfg.stream, "CUSTOM_STREAM");
        assert_eq!(cfg.filter, "custom.>");
        assert_eq!(cfg.consumer, "custom-consumer");
    }

    #[test]
    fn user_and_pass_must_be_paired() {
        assert_eq!(
            WorkerConfig::from_lookup(lookup(&[("KIND", "ALERTS_EVENT"), ("NATS_USER", "u")]))
                .unwrap_err(),
            ConfigError::UserPassMismatch
        );
        assert_eq!(
            WorkerConfig::from_lookup(lookup(&[("KIND", "ALERTS_EVENT"), ("NATS_PASS", "p")]))
                .unwrap_err(),
            ConfigError::UserPassMismatch
        );
    }

    #[test]
    fn multiple_auth_methods_are_rejected() {
        assert_eq!(
            WorkerConfig::from_lookup(lookup(&[
                ("KIND", "ALERTS_EVENT"),
                ("NATS_TOKEN", "tok"),
                ("NATS_CREDS", "/etc/nats.creds"),
            ]))
            .unwrap_err(),
            ConfigError::MultipleAuthMethods
        );
        assert_eq!(
            WorkerConfig::from_lookup(lookup(&[
                ("KIND", "ALERTS_EVENT"),
                ("NATS_TOKEN", "tok"),
                ("NATS_USER", "u"),
                ("NATS_PASS", "p"),
            ]))
            .unwrap_err(),
            ConfigError::MultipleAuthMethods
        );
    }
}
