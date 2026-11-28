import { z } from "zod";

import { KIND_DEFAULTS, isKind, type Kind } from "./kinds";

const EnvSchema = z.object({
  KIND: z.string().min(1),
  NATS_URL: z.string().min(1).default("nats://127.0.0.1:4222"),
  NATS_USER: z.string().optional(),
  NATS_PASS: z.string().optional(),
  NATS_TOKEN: z.string().optional(),
  /** Absolute path to a NATS .creds file inside the container/host. */
  NATS_CREDS: z.string().optional(),
  NATS_STREAM: z.string().optional(),
  NATS_FILTER: z.string().optional(),
  NATS_CONSUMER: z.string().optional(),
});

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

export function loadConfig(env: NodeJS.ProcessEnv = process.env): WorkerConfig {
  const parsed = EnvSchema.safeParse(env);
  if (!parsed.success) {
    const detail = parsed.error.issues
      .map((issue) => `${issue.path.join(".") || "(root)"}: ${issue.message}`)
      .join("; ");
    throw new Error(`Invalid environment: ${detail}`);
  }

  const { KIND, NATS_URL, NATS_USER, NATS_PASS, NATS_TOKEN, NATS_CREDS } =
    parsed.data;

  if (!isKind(KIND)) {
    throw new Error(
      `KIND must be one of ALERTS_EVENT | ALERTS_ADMIN (got ${JSON.stringify(KIND)})`,
    );
  }

  if ((NATS_USER && !NATS_PASS) || (!NATS_USER && NATS_PASS)) {
    throw new Error("NATS_USER and NATS_PASS must be set together");
  }

  const defaults = KIND_DEFAULTS[KIND];

  return {
    kind: KIND,
    natsUrl: NATS_URL,
    natsUser: NATS_USER,
    natsPass: NATS_PASS,
    natsToken: NATS_TOKEN,
    natsCreds: NATS_CREDS,
    stream: parsed.data.NATS_STREAM ?? defaults.stream,
    filter: parsed.data.NATS_FILTER ?? defaults.filter,
    consumer: parsed.data.NATS_CONSUMER ?? defaults.consumer,
  };
}
