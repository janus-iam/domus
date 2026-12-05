use laravel::inertia::{self, Page, props};
use laravel::prelude::*;

use crate::models::User;

const SIGNATURE_BASE: &str = "https://signature.getjanus.eu/v1";

pub async fn show(Authenticated(user): Authenticated<User>) -> Page {
    let signature_url = user
        .hash
        .as_deref()
        .filter(|hash| !hash.is_empty())
        .map(|hash| format!("{SIGNATURE_BASE}/{hash}.svg"));

    inertia::render(
        "Signature",
        props! {
            hash => user.hash,
            signatureUrl => signature_url,
        },
    )
}
