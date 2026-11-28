import type { JsMsg } from "nats";

function headersOf(msg: JsMsg): Record<string, string> {
  const out: Record<string, string> = {};
  if (!msg.headers) return out;
  for (const key of msg.headers.keys()) {
    out[key] = msg.headers.values(key).join(",");
  }
  return out;
}

function parseBody(raw: string): unknown {
  try {
    return JSON.parse(raw) as unknown;
  } catch {
    return raw;
  }
}

export function logEvent(opts: {
  kind: string;
  stream: string;
  msg: JsMsg;
}): void {
  const { kind, stream, msg } = opts;
  const body = msg.string();
  const record = {
    level: "info",
    msg: "nats.event",
    kind,
    stream,
    subject: msg.subject,
    seq: msg.seq,
    redelivered: msg.redelivered,
    headers: headersOf(msg),
    event: parseBody(body),
  };
  console.log(JSON.stringify(record));
}

export function logError(opts: {
  kind: string;
  stream: string;
  msg: JsMsg;
  err: unknown;
}): void {
  const { kind, stream, msg, err } = opts;
  console.error(
    JSON.stringify({
      level: "error",
      msg: "nats.event.process_failed",
      kind,
      stream,
      subject: msg.subject,
      seq: msg.seq,
      body: msg.string(),
      error: err instanceof Error ? err.message : String(err),
    }),
  );
}

export function logInfo(message: string, fields: Record<string, unknown> = {}) {
  console.log(JSON.stringify({ level: "info", msg: message, ...fields }));
}
