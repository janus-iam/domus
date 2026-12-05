mod config;
mod consumer;
mod kinds;
mod log;

use std::future::Future;

use async_nats::ConnectOptions;
use async_nats::jetstream;
use serde_json::json;
use thiserror::Error;

use crate::config::{ConfigError, NatsAuth, WorkerConfig};
use crate::consumer::{ConsumerError, consume_to_logs, ensure_consumer};
use crate::log::{log_fatal, log_info};

#[derive(Debug, Error)]
enum AppError {
    #[error(transparent)]
    Config(#[from] ConfigError),
    #[error("failed to connect to NATS: {0}")]
    Connect(Box<dyn std::error::Error + Send + Sync>),
    #[error("failed to load NATS credentials file: {0}")]
    Credentials(Box<dyn std::error::Error + Send + Sync>),
    #[error("failed to register shutdown signal handler: {0}")]
    Signal(#[from] std::io::Error),
    #[error(transparent)]
    Consumer(#[from] ConsumerError),
}

#[tokio::main]
async fn main() {
    if let Err(err) = run().await {
        log_fatal(&err);
        std::process::exit(1);
    }
}

async fn run() -> Result<(), AppError> {
    let config = WorkerConfig::from_env()?;
    let shutdown = shutdown_future()?;

    let mut options = ConnectOptions::new().name(format!(
        "domus-nats-event-handler-{}",
        config.kind.as_str()
    ));

    match &config.auth {
        NatsAuth::None => {}
        NatsAuth::Token(token) => {
            options = options.token(token.clone());
        }
        NatsAuth::UserPass { user, pass } => {
            options = options.user_and_password(user.clone(), pass.clone());
        }
        NatsAuth::CredsFile(creds) => {
            options = options
                .credentials_file(creds)
                .await
                .map_err(|source| AppError::Credentials(source.into()))?;
        }
    }

    log_info(
        "nats.connecting",
        json!({
            "kind": config.kind.as_str(),
            "url": config.nats_url,
            "stream": config.stream,
            "filter": config.filter,
            "consumer": config.consumer,
        }),
    );

    let client = options
        .connect(&config.nats_url)
        .await
        .map_err(|source| AppError::Connect(source.into()))?;
    let js = jetstream::new(client.clone());

    let pull_consumer = ensure_consumer(&js, &config).await?;

    if let Some(signal_name) = consume_to_logs(pull_consumer, &config, shutdown).await? {
        log_info(
            "nats.shutdown",
            json!({
                "kind": config.kind.as_str(),
                "signal": signal_name,
            }),
        );
        if let Err(err) = client.drain().await {
            log_fatal(&err);
        }
    }

    Ok(())
}

#[cfg(unix)]
fn shutdown_future() -> Result<impl Future<Output = &'static str>, std::io::Error> {
    use tokio::signal::unix::{SignalKind, signal};

    let mut sigint = signal(SignalKind::interrupt())?;
    let mut sigterm = signal(SignalKind::terminate())?;
    Ok(async move {
        tokio::select! {
            _ = sigint.recv() => "SIGINT",
            _ = sigterm.recv() => "SIGTERM",
        }
    })
}

#[cfg(not(unix))]
fn shutdown_future() -> Result<impl Future<Output = &'static str>, std::io::Error> {
    Ok(async {
        let _ = tokio::signal::ctrl_c().await;
        "SIGINT"
    })
}
