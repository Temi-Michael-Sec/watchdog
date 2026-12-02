-- Watchdog schema.
--
-- gen_random_uuid() is built into Postgres 13+, so no pgcrypto extension is
-- needed on Neon or on a local install.

CREATE TABLE IF NOT EXISTS users (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    -- The identity provider's own user id. Deliberately provider-agnostic:
    -- a Clerk user id, a Stack Auth id and a neon_auth.users_sync id all fit,
    -- so swapping providers does not require a schema change.
    external_id text NOT NULL,
    email       text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS users_external_id_key ON users (external_id);
CREATE UNIQUE INDEX IF NOT EXISTS users_email_key ON users (lower(email));

CREATE TABLE IF NOT EXISTS domains (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- host is what we connect to; registrable_domain is what RDAP is asked
    -- about. For "expired.badssl.com" those are different names.
    host               text NOT NULL,
    registrable_domain text,
    suffix             text,
    -- delegated marks a host handed out under a provider's own domain
    -- (watchdog.vercel.app). There is no registration to expire.
    delegated          boolean NOT NULL DEFAULT false,
    verified_at        timestamptz,
    verification_token text,
    created_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, host)
);

CREATE TABLE IF NOT EXISTS scans (
    id           bigserial PRIMARY KEY,
    domain_id    uuid NOT NULL REFERENCES domains (id) ON DELETE CASCADE,
    checked_at   timestamptz NOT NULL,
    severity     text NOT NULL,
    -- The scanner's output is stored verbatim. Go defines the shape and the UI
    -- consumes it unchanged; a third hand-written column mapping would buy
    -- nothing until we need to query across scans.
    cert         jsonb NOT NULL,
    registration jsonb NOT NULL,
    headers      jsonb NOT NULL
);

CREATE INDEX IF NOT EXISTS scans_domain_checked_idx
    ON scans (domain_id, checked_at DESC);

CREATE TABLE IF NOT EXISTS alerts (
    id             bigserial PRIMARY KEY,
    domain_id      uuid NOT NULL REFERENCES domains (id) ON DELETE CASCADE,
    kind           text NOT NULL,   -- 'cert' | 'registration'
    threshold_days int  NOT NULL,   -- 30 | 14 | 7 | 1
    -- The expiry this alert was about. Without it we cannot tell "already
    -- warned about this deadline" from "this is a new deadline", so we would
    -- either email every day from day 30 to day 1, or go silent after a
    -- renewal reset the clock.
    deadline       date NOT NULL,
    sent_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (domain_id, kind, threshold_days, deadline)
);
