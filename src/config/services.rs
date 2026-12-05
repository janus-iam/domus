use laravel::config::Section;

#[derive(Debug, Clone, Section)]
pub struct KeycloakConfig {
    #[env("KEYCLOAK_ISSUER", default = "https://auth.getjanus.eu/realms/dev")]
    pub issuer: String,
    #[env("KEYCLOAK_CLIENT_ID", default = "domus-web")]
    pub client_id: String,
    /// Optional. Leave unset or empty for a public PKCE client (`domus-web`),
    /// or set to authenticate a confidential PKCE client.
    #[env("KEYCLOAK_CLIENT_SECRET")]
    pub client_secret: Option<String>,
    #[env("KEYCLOAK_REDIRECT_URI", default = "/auth/keycloak/callback")]
    pub redirect_uri: String,
}

impl KeycloakConfig {
    pub fn trimmed_issuer(&self) -> &str {
        self.issuer.trim_end_matches('/')
    }

    pub fn non_empty_secret(&self) -> Option<&str> {
        self.client_secret
            .as_deref()
            .map(str::trim)
            .filter(|secret| !secret.is_empty())
    }
}

#[derive(Debug, Clone, Section)]
pub struct ClickHouseConfig {
    #[env("CLICKHOUSE_URL", default = "https://events.getjanus.eu")]
    pub url: String,
    #[env("CLICKHOUSE_USER", default = "default")]
    pub user: String,
    #[env("CLICKHOUSE_PASSWORD", default = "")]
    pub password: String,
    #[env("CLICKHOUSE_DATABASE", default = "keycloak_events")]
    pub database: String,
    #[env("CLICKHOUSE_EVENTS_TABLE", default = "events")]
    pub events_table: String,
}
