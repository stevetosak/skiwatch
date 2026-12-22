-- +goose Up

-- One trip that people follow, at /w/<slug>.
CREATE TABLE watches (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug       text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    title      text NOT NULL CHECK (title <> ''),
    starts_on  date NOT NULL,
    ends_on    date NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_on >= starts_on)
);

-- A sender that may post reports for one watch. Only the SHA-256 of its token
-- is here; a set revoked_at refuses the token and keeps the reports.
CREATE TABLE reporters (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    watch_id   bigint NOT NULL REFERENCES watches (id),
    name       text NOT NULL CHECK (name <> ''),
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    created_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    UNIQUE (id, watch_id) -- the target of the foreign key in reports
);

-- One run of a reporter, stored whole. generated_at is the reporter's clock,
-- received_at is ours.
CREATE TABLE reports (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    watch_id     bigint NOT NULL,
    reporter_id  bigint NOT NULL,
    run_id       text NOT NULL CHECK (run_id <> ''),
    generated_at timestamptz NOT NULL,
    received_at  timestamptz NOT NULL DEFAULT now(),
    body         jsonb NOT NULL CHECK (jsonb_typeof(body) = 'object'),
    UNIQUE (watch_id, run_id),
    FOREIGN KEY (reporter_id, watch_id) REFERENCES reporters (id, watch_id)
);

CREATE INDEX reports_latest ON reports (watch_id, received_at DESC);

-- +goose Down
DROP TABLE reports;
DROP TABLE reporters;
DROP TABLE watches;
