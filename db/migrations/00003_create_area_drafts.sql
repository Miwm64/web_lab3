-- +goose Up
CREATE TABLE area_drafts (
    revision BIGINT PRIMARY KEY,
    offset_x DOUBLE PRECISION NOT NULL,
    offset_y DOUBLE PRECISION NOT NULL,
    rotation_radians DOUBLE PRECISION NOT NULL
);

INSERT INTO area_drafts (revision, offset_x, offset_y, rotation_radians)
VALUES (1, 0, 0, 0);

-- +goose Down
DROP TABLE area_drafts;
