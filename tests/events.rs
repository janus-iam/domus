use app::models::User;
use laravel::http::{Method, client};
use laravel::testing::prelude::*;

fn event_row(id: &str, user_id: &str, event_type: &str, seq: u64) -> String {
    json!({
        "id": id,
        "time": "2026-12-05T20:00:00Z",
        "type": event_type,
        "realm_id": "domus",
        "realm_name": "domus",
        "client_id": "domus-web",
        "user_id": user_id,
        "session_id": "sess-1",
        "ip_address": "127.0.0.1",
        "error": null,
        "details": "{\"auth_method\":\"openid-connect\"}",
        "nats_seq": seq,
        "ingested_at": "2026-12-05T20:00:01Z"
    })
    .to_string()
}

#[laravel::test]
async fn events_are_strictly_scoped_per_user(app: Application) -> laravel::Result<()> {
    let alice = User::factory().with_keycloak("kc-alice").create().await?;
    let bob = User::factory().with_keycloak("kc-bob").create().await?;

    let http = client::fake()
        .with("events.example.test*", |request: &client::Request| {
            if request.url().contains("param_userId=kc-alice") {
                client::response().body(event_row("evt-a", "kc-alice", "LOGIN", 1))
            } else if request.url().contains("param_userId=kc-bob") {
                client::response().body(event_row("evt-b", "kc-bob", "UPDATE_PROFILE", 2))
            } else {
                client::response().status(500).body("unexpected user filter")
            }
        })
        .prevent_stray_requests();

    app.get("/events")
        .acting_as(&alice)
        .await
        .assert_ok()
        .assert_inertia()
        .component("Events")
        .equals("keycloakUserId", "kc-alice")
        .has_count("rows", 1)
        .equals("rows.0.id", "evt-a")
        .equals("rows.0.user_id", "kc-alice");

    app.get("/events")
        .acting_as(&bob)
        .await
        .assert_ok()
        .assert_inertia()
        .component("Events")
        .equals("keycloakUserId", "kc-bob")
        .has_count("rows", 1)
        .equals("rows.0.id", "evt-b")
        .equals("rows.0.user_id", "kc-bob");

    http.assert_sent(|request| {
        request.method() == Method::POST
            && request.url().contains("database=keycloak_events")
            && request.url().contains("param_userId=kc-alice")
    });
    http.assert_sent(|request| {
        request.method() == Method::POST && request.url().contains("param_userId=kc-bob")
    });

    Ok(())
}

#[laravel::test]
async fn unlinked_user_never_queries_unfiltered_events(app: Application) -> laravel::Result<()> {
    let unlinked = User::factory().create().await?;
    let http = client::fake().prevent_stray_requests();

    app.get("/events")
        .acting_as(&unlinked)
        .await
        .assert_ok()
        .assert_inertia()
        .component("Events")
        .equals("keycloakUserId", serde_json::Value::Null)
        .has_count("rows", 0)
        .equals("error", serde_json::Value::Null);

    http.assert_nothing_sent();

    Ok(())
}

#[laravel::test]
async fn clickhouse_failure_renders_error_cleanly(app: Application) -> laravel::Result<()> {
    let user = User::factory().with_keycloak("kc-fail").create().await?;
    let _http = client::fake()
        .with("events.example.test*", client::response().status(502).body("upstream timeout"))
        .prevent_stray_requests();

    app.get("/events")
        .acting_as(&user)
        .await
        .assert_ok()
        .assert_inertia()
        .component("Events")
        .has_count("rows", 0)
        .equals("error", "Unable to load events right now. Please try again later.");

    Ok(())
}
