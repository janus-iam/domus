use std::future::Future;

use async_nats::jetstream::{self, consumer::PullConsumer};
use futures_util::StreamExt;
use serde_json::json;
use thiserror::Error;

use crate::config::WorkerConfig;
use crate::log::{log_error, log_event, log_info};

#[derive(Debug, Error)]
pub enum ConsumerError {
    #[error("failed to access stream `{stream}`: {source}")]
    Stream {
        stream: String,
        #[source]
        source: Box<dyn std::error::Error + Send + Sync>,
    },
    #[error("failed to ensure consumer `{consumer}` on stream `{stream}`: {source}")]
    Ensure {
        stream: String,
        consumer: String,
        #[source]
        source: Box<dyn std::error::Error + Send + Sync>,
    },
    #[error("failed to start message consumer: {0}")]
    Messages(Box<dyn std::error::Error + Send + Sync>),
    #[error("failed while reading messages: {0}")]
    Read(Box<dyn std::error::Error + Send + Sync>),
}

pub async fn ensure_consumer(
    js: &jetstream::Context,
    config: &WorkerConfig,
) -> Result<PullConsumer, ConsumerError> {
    let stream = js
        .get_stream(&config.stream)
        .await
        .map_err(|source| ConsumerError::Stream {
            stream: config.stream.clone(),
            source: source.into(),
        })?;

    let consumer = stream
        .get_or_create_consumer(
            &config.consumer,
            jetstream::consumer::pull::Config {
                durable_name: Some(config.consumer.clone()),
                ack_policy: jetstream::consumer::AckPolicy::Explicit,
                deliver_policy: jetstream::consumer::DeliverPolicy::New,
                filter_subject: config.filter.clone(),
                ..Default::default()
            },
        )
        .await
        .map_err(|source| ConsumerError::Ensure {
            stream: config.stream.clone(),
            consumer: config.consumer.clone(),
            source: source.into(),
        })?;

    log_info(
        "nats.consumer.ready",
        json!({
            "kind": config.kind.as_str(),
            "stream": config.stream,
            "consumer": config.consumer,
            "filter": config.filter,
        }),
    );

    Ok(consumer)
}

pub async fn consume_to_logs<F>(
    consumer: PullConsumer,
    config: &WorkerConfig,
    shutdown: F,
) -> Result<Option<&'static str>, ConsumerError>
where
    F: Future<Output = &'static str>,
{
    log_info(
        "nats.consumer.listening",
        json!({
            "kind": config.kind.as_str(),
            "stream": config.stream,
            "filter": config.filter,
            "consumer": config.consumer,
        }),
    );

    let mut messages = consumer
        .messages()
        .await
        .map_err(|source| ConsumerError::Messages(source.into()))?;

    tokio::pin!(shutdown);

    loop {
        let next = tokio::select! {
            biased;
            signal_name = &mut shutdown => return Ok(Some(signal_name)),
            message = messages.next() => message,
        };

        let Some(message) = next else {
            return Ok(None);
        };
        let message = message.map_err(|source| ConsumerError::Read(source.into()))?;

        // Log-only sink: emit structured JSON then ACK. Cooperative shutdown above ensures
        // an already-pulled message finishes logging and ACKing before draining.
        log_event(config.kind, &config.stream, &message);
        if let Err(err) = message.ack().await {
            log_error(config.kind, &config.stream, &message, &err);
            let _ = message
                .ack_with(async_nats::jetstream::AckKind::Nak(None))
                .await;
        }
    }
}
