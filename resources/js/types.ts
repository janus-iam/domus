export interface DomusUser {
  id: number;
  name: string;
  email: string;
  email_verified_at: string | null;
  image: string | null;
  plain_email: string | null;
  hash: string | null;
  keycloak_id: string | null;
  created_at: string;
  updated_at: string;
}

export interface SharedPageProps {
  name: string;
  auth: {
    user: DomusUser | null;
  };
  status: string | null;
  error: string | { status: number; message: string } | null;
  [key: string]: unknown;
}

export interface KeycloakEvent {
  id: string | null;
  time: string;
  type: string | null;
  realm_id: string | null;
  realm_name: string | null;
  client_id: string | null;
  user_id: string | null;
  session_id: string | null;
  ip_address: string | null;
  error: string | null;
  details: string;
  nats_seq: string | number;
  ingested_at: string;
}
