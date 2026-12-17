-- Existing accounts retain access. Only a successful challenge sets this timestamp.
ALTER TABLE users ADD COLUMN email_verified_at timestamptz;

CREATE TABLE pending_registrations (
    email text PRIMARY KEY,
    username text NOT NULL,
    password_hash text NOT NULL,
    time_zone text NOT NULL,
    token_hash bytea NOT NULL UNIQUE,
    code_mac bytea NOT NULL,
    attempts_left smallint NOT NULL CHECK (attempts_left BETWEEN 0 AND 5),
    expires_at timestamptz NOT NULL,
    discard_at timestamptz NOT NULL
);

-- No direct identifiers or mail contents in the short-lived delivery counters.
CREATE TABLE registration_sends (
    email_hash bytea NOT NULL,
    ip_hash bytea NOT NULL,
    sent_at timestamptz NOT NULL
);

---- create above / drop below ----

DROP TABLE registration_sends;
DROP TABLE pending_registrations;
ALTER TABLE users DROP COLUMN email_verified_at;
