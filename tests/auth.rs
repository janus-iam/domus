use app::models::User;
use laravel::http::{Method, client};
use laravel::testing::prelude::*;
use url::Url;

fn app_with_secret() -> Application {
    app::testing::configure()
        .with_env("KEYCLOAK_CLIENT_SECRET", "super-secret-value")
        .create()
}

#[laravel::test]
async fn guests_are_redirected_from_protected_routes(app: Application) {
    for path in ["/dashboard", "/events", "/signature", "/profile"] {
        app.get(path).await.assert_redirect_to("/");
    }
}

#[laravel::test]
async fn public_pkce_keycloak_login_creates_user_and_maps_custom_claims(
    app: Application,
) -> laravel::Result<()> {
    let http = client::fake()
        .with(
            "auth.example.test/realms/domus/protocol/openid-connect/token",
            json!({
                "access_token": "kc-access-token",
                "token_type": "Bearer",
                "id_token": "kc-id-token"
            }),
        )
        .with(
            "auth.example.test/realms/domus/protocol/openid-connect/userinfo",
            json!({
                "sub": "kc-sub-alice",
                "username": "alice",
                "email": "alice@getjanus.eu",
                "email_verified": true,
                "picture": "https://cdn.getjanus.eu/avatars/alice.png",
                "plain_email": "alice.plain@example.eu",
                "hash": "deadbeef1234"
            }),
        )
        .prevent_stray_requests();

    let redirect = app.get("/auth/keycloak/redirect").await;
    redirect.assert_redirect();

    let location = redirect
        .header("location")
        .expect("redirect must include Location header");
    let parsed = Url::parse(location).expect("valid authorize URL");
    assert_eq!(parsed.host_str(), Some("auth.example.test"));

    let query: std::collections::HashMap<String, String> = parsed.query_pairs().into_owned().collect();
    assert_eq!(query.get("client_id").map(String::as_str), Some("domus-web"));
    assert_eq!(query.get("response_type").map(String::as_str), Some("code"));
    assert_eq!(query.get("code_challenge_method").map(String::as_str), Some("S256"));
    assert!(query.get("code_challenge").is_some_and(|v| !v.is_empty()));
    let state = query.get("state").expect("state query param").clone();

    let callback = app
        .get(format!("/auth/keycloak/callback?code=auth-code-123&state={state}"))
        .with_cookies_from(&redirect)
        .await;

    callback.assert_redirect_to("/dashboard").assert_authenticated();

    // Public PKCE client must send code_verifier and MUST NOT send client_secret.
    http.assert_sent(|request| {
        request.method() == Method::POST
            && request.url().contains("/protocol/openid-connect/token")
            && request.data()["client_id"] == "domus-web"
            && request.data()["code"] == "auth-code-123"
            && request.data()["code_verifier"].as_str().is_some_and(|v| !v.is_empty())
            && request.data().get("client_secret").is_none()
    });

    app.assert_database_has(
        "users",
        json!({
            "name": "alice",
            "email": "alice@getjanus.eu",
            "image": "https://cdn.getjanus.eu/avatars/alice.png",
            "plain_email": "alice.plain@example.eu",
            "hash": "deadbeef1234",
            "keycloak_id": "kc-sub-alice"
        }),
    )
    .await;

    // Dashboard renders authenticated user, and logout clears the session.
    app.get("/dashboard")
        .with_cookies_from(&callback)
        .await
        .assert_ok()
        .assert_inertia()
        .component("Dashboard")
        .equals("user.keycloak_id", "kc-sub-alice");

    let logout = app.post("/logout").with_cookies_from(&callback).await;
    logout.assert_redirect_to("/").assert_guest();

    Ok(())
}

#[laravel::test(app = app_with_secret)]
async fn confidential_pkce_client_sends_client_secret(app: Application) {
    let http = client::fake()
        .with(
            "auth.example.test/realms/domus/protocol/openid-connect/token",
            json!({ "access_token": "kc-secret-token" }),
        )
        .with(
            "auth.example.test/realms/domus/protocol/openid-connect/userinfo",
            json!({
                "sub": "kc-sub-bob",
                "username": "bob",
                "email": "bob@getjanus.eu",
                "email_verified": true
            }),
        )
        .prevent_stray_requests();

    let redirect = app.get("/auth/keycloak/redirect").await;
    let parsed = Url::parse(redirect.header("location").unwrap()).unwrap();
    let state = parsed
        .query_pairs()
        .find(|(k, _)| k == "state")
        .map(|(_, v)| v.into_owned())
        .unwrap();

    app.get(format!("/auth/keycloak/callback?code=secret-code&state={state}"))
        .with_cookies_from(&redirect)
        .await
        .assert_redirect_to("/dashboard")
        .assert_authenticated();

    http.assert_sent(|request| {
        request.url().contains("/protocol/openid-connect/token")
            && request.data()["client_secret"] == "super-secret-value"
            && request.data()["code_verifier"].as_str().is_some_and(|v| !v.is_empty())
    });
}

#[laravel::test]
async fn returning_keycloak_user_preserves_existing_domus_identity(
    app: Application,
) -> laravel::Result<()> {
    let existing = User::factory()
        .with_keycloak("kc-sub-existing")
        .create()
        .await?;

    let _http = client::fake()
        .with(
            "auth.example.test/realms/domus/protocol/openid-connect/token",
            json!({ "access_token": "kc-token" }),
        )
        .with(
            "auth.example.test/realms/domus/protocol/openid-connect/userinfo",
            json!({
                "sub": "kc-sub-existing",
                "username": "updated-name",
                "email": existing.email,
                "email_verified": true,
                "hash": "newhash999"
            }),
        )
        .prevent_stray_requests();

    let redirect = app.get("/auth/keycloak/redirect").await;
    let parsed = Url::parse(redirect.header("location").unwrap()).unwrap();
    let state = parsed
        .query_pairs()
        .find(|(k, _)| k == "state")
        .map(|(_, v)| v.into_owned())
        .unwrap();

    app.get(format!("/auth/keycloak/callback?code=return-code&state={state}"))
        .with_cookies_from(&redirect)
        .await
        .assert_redirect_to("/dashboard")
        .assert_authenticated_as(&existing);

    app.assert_database_count("users", 1).await;
    app.assert_database_has(
        "users",
        json!({
            "id": existing.id,
            "name": "updated-name",
            "hash": "newhash999",
            "keycloak_id": "kc-sub-existing"
        }),
    )
    .await;

    Ok(())
}

#[laravel::test]
async fn invalid_oauth_state_rejects_callback(app: Application) {
    let http = client::fake().prevent_stray_requests();

    let redirect = app.get("/auth/keycloak/redirect").await;

    app.get("/auth/keycloak/callback?code=evil-code&state=wrong-state")
        .with_cookies_from(&redirect)
        .await
        .assert_redirect_to("/")
        .assert_guest();

    http.assert_nothing_sent();
}

#[laravel::test]
async fn unverified_email_matching_existing_user_does_not_link_or_crash(
    app: Application,
) -> laravel::Result<()> {
    let existing = User::factory().create().await?;

    let _http = client::fake()
        .with(
            "auth.example.test/realms/domus/protocol/openid-connect/token",
            json!({ "access_token": "kc-token" }),
        )
        .with(
            "auth.example.test/realms/domus/protocol/openid-connect/userinfo",
            json!({
                "sub": "kc-sub-attacker",
                "username": "attacker",
                "email": existing.email,
                "email_verified": false
            }),
        )
        .prevent_stray_requests();

    let redirect = app.get("/auth/keycloak/redirect").await;
    let parsed = Url::parse(redirect.header("location").unwrap()).unwrap();
    let state = parsed
        .query_pairs()
        .find(|(k, _)| k == "state")
        .map(|(_, v)| v.into_owned())
        .unwrap();

    app.get(format!("/auth/keycloak/callback?code=unverified-code&state={state}"))
        .with_cookies_from(&redirect)
        .await
        .assert_redirect_to("/")
        .assert_guest();

    app.assert_database_count("users", 1).await;
    let reloaded = User::find(existing.id).await?.expect("user still exists");
    assert!(reloaded.keycloak_id.is_none());

    Ok(())
}

#[laravel::test]
async fn verified_email_already_linked_to_another_keycloak_sub_is_rejected(
    app: Application,
) -> laravel::Result<()> {
    let existing = User::factory()
        .with_keycloak("kc-sub-original")
        .create()
        .await?;

    let _http = client::fake()
        .with(
            "auth.example.test/realms/domus/protocol/openid-connect/token",
            json!({ "access_token": "kc-token" }),
        )
        .with(
            "auth.example.test/realms/domus/protocol/openid-connect/userinfo",
            json!({
                "sub": "kc-sub-other",
                "username": "other",
                "email": existing.email,
                "email_verified": true
            }),
        )
        .prevent_stray_requests();

    let redirect = app.get("/auth/keycloak/redirect").await;
    let parsed = Url::parse(redirect.header("location").unwrap()).unwrap();
    let state = parsed
        .query_pairs()
        .find(|(k, _)| k == "state")
        .map(|(_, v)| v.into_owned())
        .unwrap();

    app.get(format!("/auth/keycloak/callback?code=conflict-code&state={state}"))
        .with_cookies_from(&redirect)
        .await
        .assert_redirect_to("/")
        .assert_guest();

    let reloaded = User::find(existing.id).await?.expect("user still exists");
    assert_eq!(reloaded.keycloak_id.as_deref(), Some("kc-sub-original"));

    Ok(())
}

#[laravel::test]
async fn upstream_token_error_hides_raw_provider_body(app: Application) {
    let _http = client::fake()
        .with(
            "auth.example.test/realms/domus/protocol/openid-connect/token",
            client::response().status(500).body("internal-keycloak-stack-trace"),
        )
        .prevent_stray_requests();

    let redirect = app.get("/auth/keycloak/redirect").await;
    let parsed = Url::parse(redirect.header("location").unwrap()).unwrap();
    let state = parsed
        .query_pairs()
        .find(|(k, _)| k == "state")
        .map(|(_, v)| v.into_owned())
        .unwrap();

    let callback = app
        .get(format!("/auth/keycloak/callback?code=bad-code&state={state}"))
        .with_cookies_from(&redirect)
        .await;

    callback.assert_redirect_to("/").assert_guest();

    app.get("/")
        .with_cookies_from(&callback)
        .await
        .assert_ok()
        .assert_inertia()
        .equals("error", "Keycloak sign-in failed. Please try again.");
}
