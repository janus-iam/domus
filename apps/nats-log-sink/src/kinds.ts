/**
 * Worker kinds map to Keycloak alert JetStream streams.
 *
 * Stream/subject defaults follow janus-iam/nats-clickhouse-ingestion
 * (KETE → NATS). KIND values are Project shorthand (JA-22 / JA-23).
 */
export const KINDS = ["ALERTS_EVENT", "ALERTS_ADMIN"] as const;

export type Kind = (typeof KINDS)[number];

export type KindDefaults = {
  stream: string;
  filter: string;
  consumer: string;
};

export const KIND_DEFAULTS: Record<Kind, KindDefaults> = {
  ALERTS_EVENT: {
    stream: "KEYCLOAK_ALERTS_EVENTS",
    filter: "keycloak.alerts.event.>",
    consumer: "domus-log-sink-alerts-event",
  },
  ALERTS_ADMIN: {
    stream: "KEYCLOAK_ALERTS_ADMIN_EVENTS",
    filter: "keycloak.alerts.admin-event.>",
    consumer: "domus-log-sink-alerts-admin",
  },
};

export function isKind(value: string): value is Kind {
  return (KINDS as readonly string[]).includes(value);
}
