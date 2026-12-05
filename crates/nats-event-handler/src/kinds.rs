//! Worker kinds map to Keycloak alert JetStream streams.
//!
//! Stream/subject defaults follow janus-iam/nats-clickhouse-ingestion
//! (KETE → NATS). KIND values are Project shorthand (JA-22 / JA-23).

use std::str::FromStr;

use thiserror::Error;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Kind {
    AlertsEvent,
    AlertsAdmin,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct KindDefaults {
    pub stream: &'static str,
    pub filter: &'static str,
    pub consumer: &'static str,
}

impl Kind {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::AlertsEvent => "ALERTS_EVENT",
            Self::AlertsAdmin => "ALERTS_ADMIN",
        }
    }

    pub fn defaults(self) -> KindDefaults {
        match self {
            Self::AlertsEvent => KindDefaults {
                stream: "KEYCLOAK_ALERTS_EVENTS",
                filter: "keycloak.alerts.event.>",
                consumer: "domus-nats-event-handler-alerts-event",
            },
            Self::AlertsAdmin => KindDefaults {
                stream: "KEYCLOAK_ALERTS_ADMIN_EVENTS",
                filter: "keycloak.alerts.admin-event.>",
                consumer: "domus-nats-event-handler-alerts-admin",
            },
        }
    }
}

#[derive(Debug, Error, PartialEq, Eq)]
#[error("KIND must be ALERTS_EVENT or ALERTS_ADMIN, got `{0}`")]
pub struct ParseKindError(String);

impl FromStr for Kind {
    type Err = ParseKindError;

    fn from_str(value: &str) -> Result<Self, Self::Err> {
        match value {
            "ALERTS_EVENT" => Ok(Self::AlertsEvent),
            "ALERTS_ADMIN" => Ok(Self::AlertsAdmin),
            other => Err(ParseKindError(other.to_owned())),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_valid_kinds_and_defaults() {
        let event: Kind = "ALERTS_EVENT".parse().expect("valid ALERTS_EVENT");
        assert_eq!(event, Kind::AlertsEvent);
        assert_eq!(event.as_str(), "ALERTS_EVENT");
        assert_eq!(event.defaults().stream, "KEYCLOAK_ALERTS_EVENTS");
        assert_eq!(event.defaults().filter, "keycloak.alerts.event.>");
        assert_eq!(
            event.defaults().consumer,
            "domus-nats-event-handler-alerts-event"
        );

        let admin: Kind = "ALERTS_ADMIN".parse().expect("valid ALERTS_ADMIN");
        assert_eq!(admin, Kind::AlertsAdmin);
        assert_eq!(admin.as_str(), "ALERTS_ADMIN");
        assert_eq!(admin.defaults().stream, "KEYCLOAK_ALERTS_ADMIN_EVENTS");
        assert_eq!(admin.defaults().filter, "keycloak.alerts.admin-event.>");
        assert_eq!(
            admin.defaults().consumer,
            "domus-nats-event-handler-alerts-admin"
        );
    }

    #[test]
    fn rejects_unknown_kind() {
        let err = "UNKNOWN".parse::<Kind>().unwrap_err();
        assert_eq!(
            err.to_string(),
            "KIND must be ALERTS_EVENT or ALERTS_ADMIN, got `UNKNOWN`"
        );
    }
}
