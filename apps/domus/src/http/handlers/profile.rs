use laravel::inertia::{self, Page, props};
use laravel::model::update;
use laravel::prelude::*;

use crate::models::User;

#[laravel::input(fills = User)]
#[validate(authenticated)]
pub struct UpdateProfile {
    #[validate(url, max_length(2048))]
    pub image: Option<String>,
}

pub async fn show(Authenticated(user): Authenticated<User>) -> Page {
    inertia::render(
        "Profile",
        props! {
            user => user,
        },
    )
}

pub async fn update(
    Authenticated(mut user): Authenticated<User>,
    Valid(input): Valid<UpdateProfile>,
) -> laravel::Result<Redirect> {
    update!(user { ..input }).await?;

    Ok(Redirect::back().with("status", "Profile picture updated"))
}
