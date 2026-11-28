import { ENV } from "./env.server";
import { KIND_DEFAULTS, type Kind } from "./kinds";

export type WorkerConfig = {
  kind: Kind;
  natsUrl: string;
  natsUser?: string;
  natsPass?: string;
  natsToken?: string;
  natsCreds?: string;
  stream: string;
  filter: string;
  consumer: string;
};

export function loadConfig(): WorkerConfig {
  const kind = ENV.KIND as Kind;
  const natsUser = ENV.NATS_USER;
  const natsPass = ENV.NATS_PASS;

  if ((natsUser && !natsPass) || (!natsUser && natsPass)) {
    throw new Error("NATS_USER and NATS_PASS must be set together");
  }

  const defaults = KIND_DEFAULTS[kind];

  return {
    kind,
    natsUrl: ENV.NATS_URL,
    natsUser: natsUser || undefined,
    natsPass: natsPass || undefined,
    natsToken: ENV.NATS_TOKEN || undefined,
    natsCreds: ENV.NATS_CREDS || undefined,
    stream: ENV.NATS_STREAM || defaults.stream,
    filter: ENV.NATS_FILTER || defaults.filter,
    consumer: ENV.NATS_CONSUMER || defaults.consumer,
  };
}
