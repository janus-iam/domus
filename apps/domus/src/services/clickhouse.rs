use laravel::http::client;
use serde::{Deserialize, Serialize};
use serde_json::Value;

use crate::config::services::ClickHouseConfig;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct KeycloakEvent {
    pub id: Option<String>,
    pub time: String,
    #[serde(rename = "type")]
    pub event_type: Option<String>,
    pub realm_id: Option<String>,
    pub realm_name: Option<String>,
    pub client_id: Option<String>,
    pub user_id: Option<String>,
    pub session_id: Option<String>,
    pub ip_address: Option<String>,
    pub error: Option<String>,
    pub details: String,
    pub nats_seq: Value,
    pub ingested_at: String,
}

#[derive(Debug, thiserror::Error)]
pub enum ClickHouseError {
    #[error("Invalid ClickHouse events table name")]
    InvalidTableName,
    #[error("ClickHouse query failed: {0}")]
    QueryFailed(String),
    #[error("Failed to parse ClickHouse response: {0}")]
    ParseFailed(String),
}

pub fn validate_table_name(table: &str) -> Result<&str, ClickHouseError> {
    if is_safe_table_name(table) {
        Ok(table)
    } else {
        Err(ClickHouseError::InvalidTableName)
    }
}

fn is_safe_table_name(table: &str) -> bool {
    let mut parts = table.split('.');
    let first = match parts.next() {
        Some(part) if is_safe_identifier(part) => part,
        _ => return false,
    };
    let _ = first;

    match (parts.next(), parts.next()) {
        (None, None) => true,
        (Some(second), None) => is_safe_identifier(second),
        _ => false,
    }
}

fn is_safe_identifier(part: &str) -> bool {
    let mut chars = part.chars();
    let Some(first) = chars.next() else {
        return false;
    };

    (first.is_ascii_alphabetic() || first == '_')
        && chars.all(|ch| ch.is_ascii_alphanumeric() || ch == '_')
}

pub async fn list_user_events(
    config: &ClickHouseConfig,
    keycloak_user_id: &str,
    limit: u32,
) -> Result<Vec<KeycloakEvent>, ClickHouseError> {
    let table = validate_table_name(&config.events_table)?;
    let clamped_limit = limit.clamp(1, 500);

    let sql = format!(
        "SELECT id, time, type, realm_id, realm_name, client_id, user_id, session_id, ip_address, error, details, nats_seq, ingested_at FROM {table} WHERE user_id = {{userId:String}} ORDER BY time DESC LIMIT {{limit:UInt32}} FORMAT JSONEachRow"
    );

    let mut request = client::post(config.url.trim_end_matches('/'))
        .query([
            ("database", config.database.as_str()),
            ("param_userId", keycloak_user_id),
            ("param_limit", &clamped_limit.to_string()),
        ])
        .body(sql, "text/plain; charset=utf-8");

    if !config.user.is_empty() {
        request = request.basic_auth(&config.user, &config.password);
    }

    let response = request
        .await
        .map_err(|error| ClickHouseError::QueryFailed(error.to_string()))?;

    if !response.successful() {
        return Err(ClickHouseError::QueryFailed(format!(
            "HTTP {}: {}",
            response.status().as_u16(),
            response.text().trim()
        )));
    }

    let mut rows = Vec::new();
    for line in response.text().lines() {
        let trimmed = line.trim();
        if trimmed.is_empty() {
            continue;
        }
        let row: KeycloakEvent = serde_json::from_str(trimmed)
            .map_err(|error| ClickHouseError::ParseFailed(error.to_string()))?;
        rows.push(row);
    }

    Ok(rows)
}
