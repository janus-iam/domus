use laravel::inertia::{self, Page, props};
use laravel::prelude::*;

use crate::models::User;

#[laravel::auth::page(home)]
pub async fn show(Authenticated(user): Authenticated<User>) -> Page {
    inertia::render(
        "Dashboard",
        props! {
            message => "This is private",
            user => user,
        },
    )
}
