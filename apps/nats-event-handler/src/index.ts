import { connect, credsAuthenticator, type ConnectionOptions } from "nats";

import { loadConfig } from "./config";
import { consumeToLogs, ensureConsumer } from "./consumer";
import { logInfo } from "./log";

async function main() {
  const config = loadConfig();

  const opts: ConnectionOptions = {
    servers: config.natsUrl,
    name: `domus-nats-event-handler-${config.kind}`,
  };

  if (config.natsToken) {
    opts.token = config.natsToken;
  }
  if (config.natsUser) {
    opts.user = config.natsUser;
    opts.pass = config.natsPass;
  }
  if (config.natsCreds) {
    const creds = await Bun.file(config.natsCreds).arrayBuffer();
    opts.authenticator = credsAuthenticator(new Uint8Array(creds));
  }

  logInfo("nats.connecting", {
    kind: config.kind,
    url: config.natsUrl,
    stream: config.stream,
    filter: config.filter,
    consumer: config.consumer,
  });

  const nc = await connect(opts);
  const jsm = await nc.jetstreamManager();
  const js = nc.jetstream();

  await ensureConsumer(jsm, config);
  const consumer = await js.consumers.get(config.stream, config.consumer);

  const shutdown = async (signal: string) => {
    logInfo("nats.shutdown", { kind: config.kind, signal });
    await nc.drain();
    process.exit(0);
  };
  process.on("SIGINT", () => void shutdown("SIGINT"));
  process.on("SIGTERM", () => void shutdown("SIGTERM"));

  await consumeToLogs(consumer, config);
}

main().catch((err) => {
  console.error(
    JSON.stringify({
      level: "error",
      msg: "nats.fatal",
      error: err instanceof Error ? err.message : String(err),
    }),
  );
  process.exit(1);
});
