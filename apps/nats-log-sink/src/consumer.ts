import {
  AckPolicy,
  DeliverPolicy,
  type Consumer,
  type JetStreamManager,
} from "nats";

import { logError, logEvent, logInfo } from "./log";
import type { WorkerConfig } from "./config";

export async function ensureConsumer(
  jsm: JetStreamManager,
  config: WorkerConfig,
): Promise<void> {
  try {
    await jsm.consumers.info(config.stream, config.consumer);
    logInfo("nats.consumer.existing", {
      kind: config.kind,
      stream: config.stream,
      consumer: config.consumer,
    });
  } catch {
    await jsm.consumers.add(config.stream, {
      durable_name: config.consumer,
      ack_policy: AckPolicy.Explicit,
      deliver_policy: DeliverPolicy.New,
      filter_subject: config.filter,
    });
    logInfo("nats.consumer.created", {
      kind: config.kind,
      stream: config.stream,
      consumer: config.consumer,
      filter: config.filter,
    });
  }
}

export async function consumeToLogs(
  consumer: Consumer,
  config: WorkerConfig,
): Promise<void> {
  logInfo("nats.consumer.listening", {
    kind: config.kind,
    stream: config.stream,
    filter: config.filter,
    consumer: config.consumer,
  });

  const messages = await consumer.consume();
  for await (const msg of messages) {
    try {
      logEvent({ kind: config.kind, stream: config.stream, msg });
      msg.ack();
    } catch (err) {
      logError({ kind: config.kind, stream: config.stream, msg, err });
      msg.nak();
    }
  }
}
