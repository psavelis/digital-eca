-- 001_create_audit_table.sql
-- Audit log for age-verification attempts required by Lei nº 15.211/2025
-- (Digital ECA) Art. 13. No PII (CPF, name, biometric image) is stored.

CREATE TABLE IF NOT EXISTS audit_records (
    id              UUID        PRIMARY KEY,
    user_id         TEXT        NOT NULL,          -- opaque platform identifier
    request_id      TEXT        NOT NULL,          -- HTTP correlation ID
    verified_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    -- pipeline outcome flags
    cpf_valid       BOOLEAN     NOT NULL DEFAULT FALSE,
    liveness_pass   BOOLEAN     NOT NULL DEFAULT FALSE,
    liveness_score  REAL        NOT NULL DEFAULT 0,
    dob_extracted   BOOLEAN     NOT NULL DEFAULT FALSE,
    face_match      BOOLEAN     NOT NULL DEFAULT FALSE,
    similarity      REAL        NOT NULL DEFAULT 0,
    age_confirmed   BOOLEAN     NOT NULL DEFAULT FALSE,
    passed          BOOLEAN     NOT NULL DEFAULT FALSE,
    failure_reason  TEXT        NOT NULL DEFAULT ''
);

-- Index for per-user audit queries (e.g., compliance reporting).
CREATE INDEX IF NOT EXISTS idx_audit_user_id     ON audit_records (user_id);
-- Index for time-range queries used in compliance audits.
CREATE INDEX IF NOT EXISTS idx_audit_verified_at ON audit_records (verified_at DESC);
