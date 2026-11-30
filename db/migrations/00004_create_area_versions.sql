-- +goose Up
CREATE TABLE area_versions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    draft_revision BIGINT NOT NULL REFERENCES area_drafts(revision) ON DELETE RESTRICT,
    published_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO area_versions (draft_revision) VALUES (1);

-- +goose Down
DROP TABLE area_versions;
