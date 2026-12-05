use laravel::prelude::*;
use serde_json::json;

pub fn routes(route: &mut Router) {
    route.get("/health", async || {
        Json(json!({
            "status": "ok",
            "framework": "laravel-rust",
            "version": laravel::VERSION,
        }))
    });

    route.fallback(async || laravel::abort(404));
}
