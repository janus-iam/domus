-- One-time PostgreSQL backfill from Domus v2 (Better Auth tables: "user", "account")
-- into Domus v3 (Laravel Rust table: "users").
--
-- Run AFTER `./domus migrate --force` on a copy of the v2 database.
-- Active Better Auth sessions are not migrated; users re-authenticate via Keycloak.
-- Local password users from v2 (Better Auth uses scrypt) will need a password reset
-- or Keycloak sign-in because Laravel Rust hashes local passwords with Bcrypt.

INSERT INTO users (
    name,
    email,
    email_verified_at,
    password,
    image,
    plain_email,
    hash,
    keycloak_id,
    created_at,
    updated_at
)
SELECT
    u.name,
    u.email,
    CASE WHEN u.email_verified THEN u.created_at ELSE NULL END AS email_verified_at,
    NULL AS password,
    u.image,
    u.plain_email,
    u.hash,
    a.account_id AS keycloak_id,
    u.created_at,
    u.updated_at
FROM "user" AS u
LEFT JOIN LATERAL (
    SELECT account_id
    FROM account
    WHERE account.user_id = u.id
      AND account.provider_id = 'keycloak'
    ORDER BY account.updated_at DESC
    LIMIT 1
) AS a ON TRUE
ON CONFLICT (email) DO UPDATE SET
    name = EXCLUDED.name,
    image = COALESCE(EXCLUDED.image, users.image),
    plain_email = COALESCE(EXCLUDED.plain_email, users.plain_email),
    hash = COALESCE(EXCLUDED.hash, users.hash),
    keycloak_id = COALESCE(EXCLUDED.keycloak_id, users.keycloak_id),
    updated_at = GREATEST(users.updated_at, EXCLUDED.updated_at);
