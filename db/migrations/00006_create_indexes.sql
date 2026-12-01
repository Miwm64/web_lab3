-- +goose Up
CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

CREATE INDEX hits_user_id_checked_at_id_idx ON hits (user_id, checked_at, id);
CREATE INDEX hits_area_version_id_idx ON hits (area_version_id);

-- +goose Down
DROP INDEX hits_area_version_id_idx;
DROP INDEX hits_user_id_checked_at_id_idx;
DROP INDEX sessions_expires_at_idx;
DROP INDEX sessions_user_id_idx;
