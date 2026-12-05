use std::collections::BTreeMap;

use async_nats::HeaderMap;
use async_nats::jetstream::Message;
use serde_json::{Value, json};

use crate::kinds::Kind;

pub fn log_info(message: &str, fields: Value) {
    let mut record = json!({
        "level": "info",
        "msg": message,
    });
    if let (Some(object), Some(fields)) = (record.as_object_mut(), fields.as_object()) {
        for (key, value) in fields {
            object.insert(key.clone(), value.clone());
        }
    }
    println!("{record}");
}

pub fn log_event(kind: Kind, stream: &str, msg: &Message) {
    let body = String::from_utf8_lossy(&msg.payload);
    let record = json!({
        "level": "info",
        "msg": "nats.event",
        "kind": kind.as_str(),
        "stream": stream,
        "subject": msg.subject.as_str(),
        "seq": info_seq(msg),
        "redelivered": info_redelivered(msg),
        "headers": headers_of(msg.headers.as_ref()),
        "event": parse_body(&body),
    });
    println!("{record}");
}

pub fn log_error(kind: Kind, stream: &str, msg: &Message, err: &dyn std::fmt::Display) {
    let body = String::from_utf8_lossy(&msg.payload);
    let record = json!({
        "level": "error",
        "msg": "nats.event.process_failed",
        "kind": kind.as_str(),
        "stream": stream,
        "subject": msg.subject.as_str(),
        "seq": info_seq(msg),
        "body": body,
        "error": err.to_string(),
    });
    eprintln!("{record}");
}

pub fn log_fatal(err: &dyn std::fmt::Display) {
    let record = json!({
        "level": "error",
        "msg": "nats.fatal",
        "error": err.to_string(),
    });
    eprintln!("{record}");
}

fn headers_of(headers: Option<&HeaderMap>) -> BTreeMap<String, String> {
    let mut out = BTreeMap::new();
    let Some(headers) = headers else {
        return out;
    };

    for (name, values) in headers.iter() {
        let joined = values
            .iter()
            .map(|value| value.as_str())
            .collect::<Vec<_>>()
            .join(",");
        out.insert(name.to_string(), joined);
    }
    out
}

fn parse_body(raw: &str) -> Value {
    serde_json::from_str(raw).unwrap_or_else(|_| Value::String(raw.to_owned()))
}

fn info_seq(msg: &Message) -> Option<u64> {
    msg.info().ok().map(|info| info.stream_sequence)
}

fn info_redelivered(msg: &Message) -> bool {
    msg.info()
        .map(|info| info.delivered > 1)
        .unwrap_or(false)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parse_body_handles_json_and_plain_text() {
        assert_eq!(parse_body(r#"{"type":"LOGIN","id":42}"#), json!({"type": "LOGIN", "id": 42}));
        assert_eq!(parse_body("not json"), Value::String("not json".to_owned()));
    }

    #[test]
    fn headers_of_extracts_single_and_multi_value_headers() {
        assert!(headers_of(None).is_empty());

        let mut map = HeaderMap::new();
        map.insert("X-Request-Id", "req-1");
        map.append("X-Tag", "a");
        map.append("X-Tag", "b");

        let extracted = headers_of(Some(&map));
        assert_eq!(extracted.get("X-Request-Id").map(String::as_str), Some("req-1"));
        assert_eq!(extracted.get("X-Tag").map(String::as_str), Some("a,b"));
    }
}
