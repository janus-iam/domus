use laravel::inertia::{self, Props, props};
use laravel::prelude::*;

use crate::models::User;

pub struct HandleInertiaRequests;

impl inertia::Middleware for HandleInertiaRequests {
    fn configure(&self, config: inertia::Config) -> inertia::Config {
        config.encrypt_history(true)
    }

    async fn share(&self, request: &Request) -> laravel::Result<Props> {
        let user: Option<User> = request.user().await?;
        let status = request
            .session()
            .ok()
            .and_then(|session| session.get::<String>("status"));
        let error = request
            .session()
            .ok()
            .and_then(|session| session.get::<String>("error"));

        Ok(props! {
            name => laravel::config().app.name.clone(),
            auth => props! {
                user => user,
            },
            status => status,
            error => error,
        })
    }

    fn error_page(&self) -> Option<&str> {
        Some("Error")
    }
}
