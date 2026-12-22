-- +goose Up
CREATE SCHEMA lab4;

CREATE TABLE lab4.report_state (
    user_id BIGINT PRIMARY KEY REFERENCES public.users(id) ON DELETE CASCADE,
    last_cleared_at TIMESTAMPTZ
);

CREATE TABLE lab4.reports (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES lab4.report_state(user_id) ON DELETE CASCADE,
    version_a_id BIGINT NOT NULL REFERENCES public.area_versions(id) ON DELETE RESTRICT,
    version_b_id BIGINT NOT NULL REFERENCES public.area_versions(id) ON DELETE RESTRICT,
    radius DOUBLE PRECISION NOT NULL CHECK (radius BETWEEN 1 AND 4),
    a_offset_x DOUBLE PRECISION NOT NULL,
    a_offset_y DOUBLE PRECISION NOT NULL,
    a_rotation_radians DOUBLE PRECISION NOT NULL,
    b_offset_x DOUBLE PRECISION NOT NULL,
    b_offset_y DOUBLE PRECISION NOT NULL,
    b_rotation_radians DOUBLE PRECISION NOT NULL,
    started_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (version_a_id <> version_b_id)
);

CREATE TABLE lab4.report_points (
    report_id BIGINT NOT NULL REFERENCES lab4.reports(id) ON DELETE CASCADE,
    x SMALLINT NOT NULL CHECK (x BETWEEN -5 AND 3),
    y NUMERIC NOT NULL CHECK (y BETWEEN -3 AND 3 AND MOD(y, 0.3) = 0),
    hit_a BOOLEAN NOT NULL,
    hit_b BOOLEAN NOT NULL,
    PRIMARY KEY (report_id, x, y)
);

CREATE INDEX reports_user_started_at_idx ON lab4.reports (user_id, started_at DESC, id DESC);
CREATE INDEX reports_version_a_idx ON lab4.reports (version_a_id);
CREATE INDEX reports_version_b_idx ON lab4.reports (version_b_id);

-- +goose Down
DROP TABLE lab4.report_points;
DROP TABLE lab4.reports;
DROP TABLE lab4.report_state;
DROP SCHEMA lab4;
