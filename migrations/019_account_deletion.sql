ALTER TABLE users ADD COLUMN delete_at timestamptz;
CREATE INDEX users_due_deletion ON users(delete_at) WHERE delete_at IS NOT NULL;

ALTER TABLE account_codes
    DROP CONSTRAINT account_codes_purpose_check,
    ADD CONSTRAINT account_codes_purpose_check CHECK (purpose IN ('reset', 'email', 'delete')),
    ADD COLUMN session_hash bytea REFERENCES sessions(token_hash) ON DELETE CASCADE,
    ADD CONSTRAINT deletion_session_required CHECK ((purpose = 'delete') = (session_hash IS NOT NULL));

---- create above / drop below ----

-- Never silently reactivate accounts by dropping their deadlines.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM users WHERE delete_at IS NOT NULL) THEN
        RAISE EXCEPTION 'Cannot remove pending account deletion deadlines';
    END IF;
END $$;
DELETE FROM account_codes WHERE purpose = 'delete';
ALTER TABLE account_codes
    DROP CONSTRAINT deletion_session_required,
    DROP COLUMN session_hash,
    DROP CONSTRAINT account_codes_purpose_check,
    ADD CONSTRAINT account_codes_purpose_check CHECK (purpose IN ('reset', 'email'));
ALTER TABLE users DROP COLUMN delete_at;
