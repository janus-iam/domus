use app::models::User;
use laravel::testing::prelude::*;

#[laravel::test]
async fn signature_page_renders_identicon_url_when_hash_present(
    app: Application,
) -> laravel::Result<()> {
    let user = User::factory().with_hash("abc123def456").create().await?;

    app.get("/signature")
        .acting_as(&user)
        .await
        .assert_ok()
        .assert_inertia()
        .component("Signature")
        .equals("hash", "abc123def456")
        .equals("signatureUrl", "https://signature.getjanus.eu/v1/abc123def456.svg");

    Ok(())
}

#[laravel::test]
async fn profile_picture_can_be_updated_and_cleared(app: Application) -> laravel::Result<()> {
    let user = User::factory().create().await?;

    app.get("/profile")
        .acting_as(&user)
        .await
        .assert_ok()
        .assert_inertia()
        .component("Profile")
        .equals("user.email", user.email.as_str());

    app.patch("/profile")
        .acting_as(&user)
        .from("/profile")
        .json(json!({ "image": "https://cdn.getjanus.eu/avatars/custom.png" }))
        .await
        .assert_redirect_to("/profile");

    app.assert_database_has(
        "users",
        json!({
            "id": user.id,
            "image": "https://cdn.getjanus.eu/avatars/custom.png"
        }),
    )
    .await;

    // Invalid URL is rejected with validation error on `image`.
    app.patch("/profile")
        .acting_as(&user)
        .from("/profile")
        .json(json!({ "image": "not-a-valid-url" }))
        .await
        .assert_invalid(&["image"]);

    // Reload the user from the database before clearing the image URL
    // (acting_as passes the in-memory User instance directly).
    let refreshed = User::find(user.id).await?.expect("user exists");
    app.patch("/profile")
        .acting_as(&refreshed)
        .from("/profile")
        .json(json!({ "image": "" }))
        .await
        .assert_redirect_to("/profile");

    app.assert_database_has(
        "users",
        json!({
            "id": user.id,
            "image": null
        }),
    )
    .await;

    Ok(())
}
