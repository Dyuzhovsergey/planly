ALTER TABLE events ADD COLUMN reminder_minutes integer NOT NULL DEFAULT 0
    CHECK (reminder_minutes BETWEEN 0 AND 525600);

CREATE TABLE push_devices (
    token text PRIMARY KEY CHECK (char_length(token) BETWEEN 1 AND 2048),
    session_hash bytea NOT NULL UNIQUE REFERENCES sessions(token_hash) ON DELETE CASCADE
);

CREATE TABLE push_deliveries (
    token text NOT NULL REFERENCES push_devices(token) ON DELETE CASCADE,
    delivery_key text NOT NULL,
    claimed_until timestamptz NOT NULL,
    sent boolean NOT NULL DEFAULT false,
    PRIMARY KEY (token, delivery_key)
);

---- create above / drop below ----

DROP TABLE push_deliveries;
DROP TABLE push_devices;
ALTER TABLE events DROP COLUMN reminder_minutes;
