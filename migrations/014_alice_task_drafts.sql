CREATE TABLE alice_task_drafts (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 grant_id uuid NOT NULL REFERENCES oauth_grants(id) ON DELETE CASCADE,
 user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 payload jsonb NOT NULL CHECK(jsonb_typeof(payload)='object'),
 expires_at timestamptz NOT NULL,
 task_id uuid REFERENCES tasks(id) ON DELETE SET NULL,
 completed boolean NOT NULL DEFAULT false
);
CREATE TABLE alice_task_sessions (
 grant_id uuid NOT NULL REFERENCES oauth_grants(id) ON DELETE CASCADE,
 session_id text NOT NULL,
 subject_hash text NOT NULL,
 draft_id uuid REFERENCES alice_task_drafts(id),
 last_message integer NOT NULL DEFAULT -1,
 PRIMARY KEY(grant_id,session_id)
);
CREATE TABLE alice_task_receipts (
 grant_id uuid NOT NULL REFERENCES oauth_grants(id) ON DELETE CASCADE,
 session_id text NOT NULL,
 message_id integer NOT NULL CHECK(message_id>=0),
 fingerprint text NOT NULL CHECK(length(fingerprint)=64),
 reply jsonb NOT NULL,
 PRIMARY KEY(grant_id,session_id,message_id),
 FOREIGN KEY(grant_id,session_id) REFERENCES alice_task_sessions(grant_id,session_id) ON DELETE CASCADE
);
CREATE INDEX alice_task_drafts_owner ON alice_task_drafts(user_id,expires_at);

---- create above / drop below ----
DROP TABLE alice_task_receipts;
DROP TABLE alice_task_sessions;
DROP TABLE alice_task_drafts;
