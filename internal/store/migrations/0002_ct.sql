-- Certificate Transparency observations.
--
-- Storing these is what turns discovery into detection: the first time a
-- fingerprint is inserted for a domain, that certificate is new, and a
-- certificate nobody requested is the earliest external sign that a DNS or
-- registrar account has been taken over.

CREATE TABLE IF NOT EXISTS ct_certificates (
    id          bigserial PRIMARY KEY,
    domain_id   uuid NOT NULL REFERENCES domains (id) ON DELETE CASCADE,
    -- Computed from the names and validity window rather than taken from the
    -- aggregator, so switching source does not re-report every certificate.
    fingerprint text NOT NULL,
    dns_names   text[] NOT NULL,
    issuer      text,
    not_before  timestamptz,
    not_after   timestamptz,
    first_seen  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (domain_id, fingerprint)
);

CREATE INDEX IF NOT EXISTS ct_certificates_domain_seen_idx
    ON ct_certificates (domain_id, first_seen DESC);
