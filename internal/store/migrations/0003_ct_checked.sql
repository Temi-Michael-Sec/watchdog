-- When this domain's Certificate Transparency logs were last read
-- successfully. NULL means never: the dashboard must then say "not checked
-- yet", because "no other hostnames found" would be a claim nobody verified.
ALTER TABLE domains ADD COLUMN IF NOT EXISTS ct_checked_at timestamptz;

-- Domains that already have stored certificates were demonstrably checked, and
-- the newest first_seen is a true lower bound for when. Only NULLs are filled,
-- so re-running this on every boot changes nothing once each successful check
-- sets the column itself.
UPDATE domains d
SET ct_checked_at = c.seen
FROM (
    SELECT domain_id, max(first_seen) AS seen
    FROM ct_certificates
    GROUP BY domain_id
) c
WHERE d.id = c.domain_id AND d.ct_checked_at IS NULL;
