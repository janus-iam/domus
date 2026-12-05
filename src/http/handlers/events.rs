use laravel::config::Section;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;

use crate::config::services::ClickHouseConfig;
use crate::models::User;
use crate::services::clickhouse;

#[laravel::query]
pub struct EventsQuery {
    pub limit: Option<u32>,
}

pub async fn index(
    Authenticated(user): Authenticated<User>,
    config: Section<ClickHouseConfig>,
    Query(query): Query<EventsQuery>,
) -> Page {
    let limit = query.limit.unwrap_or(100).clamp(1, 500);
    let table = config.events_table.clone();

    let Some(keycloak_user_id) = user.keycloak_id.as_deref().filter(|id| !id.is_empty()) else {
        // Security invariant: never query unfiltered ClickHouse events when the account
        // has no linked Keycloak subject identifier.
        return inertia::render(
            "Events",
            props! {
                table => table,
                keycloakUserId => Option::<String>::None,
                rows => Vec::<clickhouse::KeycloakEvent>::new(),
                error => Option::<String>::None,
            },
        );
    };

    match clickhouse::list_user_events(&config, keycloak_user_id, limit).await {
        Ok(rows) => inertia::render(
            "Events",
            props! {
                table => table,
                keycloakUserId => Some(keycloak_user_id.to_owned()),
                rows => rows,
                error => Option::<String>::None,
            },
        ),
        Err(error) => {
            tracing::error!(%error, "Failed to query ClickHouse events");
            inertia::render(
                "Events",
                props! {
                    table => table,
                    keycloakUserId => Some(keycloak_user_id.to_owned()),
                    rows => Vec::<clickhouse::KeycloakEvent>::new(),
                    error => Some("Unable to load events right now. Please try again later.".to_owned()),
                },
            )
        }
    }
}
