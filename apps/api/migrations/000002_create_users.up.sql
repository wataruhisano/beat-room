-- Beatmakerのaccount（ADR 0004、ADR 0011）
-- 業務tableはusers.idを参照し、Firebase UID（auth_subject）を持たない
CREATE TABLE users (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    auth_subject text        NOT NULL UNIQUE,
    display_name text,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_auth_subject_not_blank CHECK (auth_subject <> '')
);
