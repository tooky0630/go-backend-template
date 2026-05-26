-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS examples (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_examples_name ON examples(name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_examples_name;
DROP TABLE IF EXISTS examples;
-- +goose StatementEnd
