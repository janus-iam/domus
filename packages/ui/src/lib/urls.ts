const ABSOLUTE_URL = /^https?:\/\//i;

/** Public object-storage prefix for Janus profile pictures (`1.jpg`, `42.jpg?v=123`). */
export const PHOTO_URL_PREFIX =
  "https://axqnak7nlbme.compat.objectstorage.eu-paris-1.oraclecloud.com/janus-pictures";

/** Public identicon API prefix. Canonical SVG form is `{prefix}/{input}.svg`. */
export const IDENTICON_URL_PREFIX = "https://signature.getjanus.eu/v1";

export type AnnuaireLink = {
  id: string;
  name: string;
  href: string;
  description: string;
};

/** Live Janus destinations for apps that need a shared directory of links. */
export const annuaire = [
  {
    id: "website",
    name: "Janus",
    href: "https://getjanus.eu",
    description: "Public site for the Janus identity platform.",
  },
  {
    id: "docs",
    name: "Documentation",
    href: "https://getjanus.eu/docs",
    description: "Guides for Domus, identicons, KaC, container, events, and related pieces.",
  },
  {
    id: "blog",
    name: "Blog",
    href: "https://getjanus.eu/blog",
    description: "Journal notes, including Security Signature and passkeys.",
  },
  {
    id: "governance",
    name: "Governance",
    href: "https://getjanus.eu/governance",
    description: "Realms, disabled Keycloak features, and data location.",
  },
  {
    id: "domus",
    name: "Domus",
    href: "https://domus.getjanus.eu",
    description: "Home app for Janus accounts, sessions, pictures, and security signature.",
  },
  {
    id: "account",
    name: "Keycloak account console",
    href: "https://auth.getjanus.eu/realms/prod/account/",
    description: "Production account console for the canens realm.",
  },
  {
    id: "account-dev",
    name: "Keycloak account console (dev)",
    href: "https://auth.getjanus.eu/realms/dev/account/",
    description: "Development account console for the proca realm.",
  },
  {
    id: "auth",
    name: "Keycloak",
    href: "https://auth.getjanus.eu",
    description: "Janus identity provider.",
  },
  {
    id: "identicons",
    name: "Identicons",
    href: "https://signature.getjanus.eu",
    description: "Deterministic SVG identicons and Security Signature images.",
  },
  {
    id: "github",
    name: "GitHub",
    href: "https://github.com/janus-iam",
    description: "Open-source Janus repositories.",
  },
  {
    id: "media-kit",
    name: "Media kit",
    href: "https://github.com/janus-iam/media-kit",
    description: "Logos, mascots, and brand images.",
  },
] as const satisfies readonly AnnuaireLink[];

export function photoFullUrl(picture: string): string {
  return joinPrefix(PHOTO_URL_PREFIX, picture);
}

export function identiconFullUrl(input: string): string {
  const value = input.trim();
  if (!value || ABSOLUTE_URL.test(value)) {
    return value;
  }
  const path = value.replace(/^\/+/, "");
  const withExtension = path.toLowerCase().endsWith(".svg") ? path : `${path}.svg`;
  return joinPrefix(IDENTICON_URL_PREFIX, withExtension);
}

export function keycloakAccountUrl(realm: "prod" | "dev" | "ops" = "prod"): string {
  return `https://auth.getjanus.eu/realms/${realm}/account/`;
}

function joinPrefix(prefix: string, value: string): string {
  const trimmed = value.trim();
  if (!trimmed || ABSOLUTE_URL.test(trimmed)) {
    return trimmed;
  }
  return `${prefix}/${trimmed.replace(/^\/+/, "")}`;
}
