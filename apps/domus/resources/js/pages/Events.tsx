import { Head } from "@inertiajs/react";

import Layout from "@/components/layout";
import type { KeycloakEvent } from "@/types";

const COLUMNS = [
  "time",
  "type",
  "realm_name",
  "client_id",
  "ip_address",
  "error",
  "session_id",
  "details",
  "nats_seq",
  "ingested_at",
] as const;

interface EventsProps {
  table: string;
  keycloakUserId: string | null;
  rows: KeycloakEvent[];
  error: string | null;
}

export default function Events({ table, keycloakUserId, rows, error }: EventsProps) {
  return (
    <Layout>
      <Head title="Events" />
      <div className="container mx-auto max-w-6xl space-y-6 px-4 py-6">
        <div>
          <h1 className="text-2xl font-semibold">Events</h1>
          <p className="text-muted-foreground text-sm">
            Keycloak events from <code className="text-xs">{table}</code>
            {keycloakUserId
              ? ` for user ${keycloakUserId}`
              : " — no linked Keycloak account (events are hidden until your account is linked)."}
          </p>
        </div>

        {error ? (
          <pre className="bg-destructive/10 text-destructive overflow-x-auto rounded-lg p-4 text-xs">
            {error}
          </pre>
        ) : null}

        {!error && keycloakUserId && rows.length === 0 ? (
          <p className="text-muted-foreground text-sm">No events found.</p>
        ) : null}

        {rows.length > 0 ? (
          <div className="overflow-x-auto rounded-lg border">
            <table className="w-full text-left text-xs">
              <thead className="bg-muted">
                <tr>
                  {COLUMNS.map((column) => (
                    <th key={column} className="px-3 py-2 font-medium whitespace-nowrap">
                      {column}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {rows.map((row) => (
                  <tr
                    key={`${row.id ?? "row"}-${String(row.nats_seq)}`}
                    className="border-t align-top"
                  >
                    {COLUMNS.map((column) => (
                      <td key={column} className="px-3 py-2">
                        {formatCell(column, row[column])}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : null}
      </div>
    </Layout>
  );
}

function formatCell(column: (typeof COLUMNS)[number], value: unknown) {
  if (value == null || value === "") return "—";

  if (column === "details" && typeof value === "string") {
    try {
      return (
        <pre className="max-w-xs overflow-x-auto whitespace-pre-wrap">
          {JSON.stringify(JSON.parse(value), null, 2)}
        </pre>
      );
    } catch {
      return <span className="whitespace-nowrap">{value}</span>;
    }
  }

  if (typeof value === "string" || typeof value === "number" || typeof value === "boolean") {
    return <span className="whitespace-nowrap">{String(value)}</span>;
  }

  return <span className="whitespace-nowrap">{JSON.stringify(value)}</span>;
}
