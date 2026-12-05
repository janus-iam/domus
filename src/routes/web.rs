use laravel::auth::Authenticate;
use laravel::http::middleware::PreventRequestForgery;
use laravel::prelude::*;

use crate::http::handlers::{auth, dashboard, events, home, profile, signature};

pub fn routes(route: &mut Router) {
    route.get("/", home::show);
    route.get("/auth/keycloak/redirect", auth::redirect);
    route.get("/auth/keycloak/callback", auth::callback);

    route.middleware(Authenticate).group(|route| {
        route.post("/logout", auth::logout);
        route.get("/dashboard", dashboard::show);
        route.get("/events", events::index);
        route.get("/signature", signature::show);
        route.get("/profile", profile::show);
        route.patch("/profile", profile::update);
    });

    route
        .fallback(async || laravel::abort(404))
        .without_middleware::<PreventRequestForgery>();
}
