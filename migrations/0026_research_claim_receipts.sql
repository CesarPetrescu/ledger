-- The dispatcher's request owns at most one attempt. Keep a successful receipt even
-- after a task is deleted, so a delayed retry cannot consume an unrelated task.
CREATE TABLE research_claim_receipt (
  key_id bigint NOT NULL REFERENCES api_key(id) ON DELETE CASCADE,
  request_id uuid NOT NULL,
  handoff_id bigint,
  attempt integer,
  reason text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (key_id, request_id),
  CHECK ((handoff_id IS NULL) = (attempt IS NULL))
);
CREATE INDEX research_empty_claim_age ON research_claim_receipt(key_id, created_at) WHERE handoff_id IS NULL;
