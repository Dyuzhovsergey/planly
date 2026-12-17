-- Each account has at most one active code for each purpose. Verification
-- exchanges a reset code for a separate, high-entropy single-use grant.
CREATE TABLE account_codes (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    purpose text NOT NULL CHECK (purpose IN ('reset', 'email')),
    email text NOT NULL,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    code_mac bytea CHECK (octet_length(code_mac) = 32),
    attempts_left smallint NOT NULL CHECK (attempts_left BETWEEN 0 AND 5),
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, purpose),
    CHECK (code_mac IS NOT NULL OR purpose = 'reset')
);

---- create above / drop below ----

DROP TABLE account_codes;
