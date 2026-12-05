use laravel::inertia::{self, Page, props};

#[laravel::auth::page(login)]
pub async fn show() -> Page {
    inertia::render(
        "Home",
        props! {
            health => props! {
                status => "connected",
                framework => "Laravel Rust",
                version => laravel::VERSION,
            },
        },
    )
}
