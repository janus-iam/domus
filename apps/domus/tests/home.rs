use laravel::testing::prelude::*;

#[laravel::test]
async fn home_page_renders_and_health_endpoints_respond(app: Application) {
    app.get("/")
        .await
        .assert_ok()
        .assert_inertia()
        .component("Home")
        .has("health.status");

    app.get("/up").await.assert_ok();

    app.get("/api/health")
        .await
        .assert_ok()
        .assert_json_matches(|json| {
            json.equals("status", "ok")
                .equals("framework", "laravel-rust")
                .has("version")
                .etc()
        });
}
