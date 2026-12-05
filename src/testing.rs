use laravel::Application;
use laravel::foundation::ApplicationBuilder;

/// Create a fresh application for tests using an isolated SQLite database.
pub fn create() -> Application {
    configure().create()
}

pub fn configure() -> ApplicationBuilder {
    crate::configure()
        .for_testing(env!("CARGO_MANIFEST_DIR"))
        .with_envs([
            ("APP_ENV", "testing"),
            ("APP_DEBUG", "true"),
            ("APP_URL", "http://localhost"),
            ("BCRYPT_ROUNDS", "4"),
            ("BROADCAST_CONNECTION", "discard"),
            ("CACHE_STORE", "memory"),
            ("DB_CONNECTION", "sqlite"),
            ("DATABASE_URL", "sqlite::memory:"),
            ("FEATURE_STORE", "memory"),
            ("INERTIA_SSR", "false"),
            ("MAIL_MAILER", "log"),
            ("OTEL_SDK_DISABLED", "true"),
            ("QUEUE_CONNECTION", "sync"),
            ("SEARCH_ENGINE", "database"),
            ("SESSION_DRIVER", "memory"),
            ("SMS_SENDER", "log"),
            ("WORKFLOW_STORE", "memory"),
            ("KEYCLOAK_ISSUER", "https://auth.example.test/realms/domus"),
            ("KEYCLOAK_CLIENT_ID", "domus-web"),
            ("KEYCLOAK_CLIENT_SECRET", ""),
            ("CLICKHOUSE_URL", "https://events.example.test"),
            ("CLICKHOUSE_USER", "default"),
            ("CLICKHOUSE_PASSWORD", "test-secret"),
            ("CLICKHOUSE_DATABASE", "keycloak_events"),
            ("CLICKHOUSE_EVENTS_TABLE", "events"),
        ])
        .refresh_database()
}
