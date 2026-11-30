-- +goose Up

CREATE TYPE user_role AS ENUM ('owner', 'admin', 'user');

CREATE TABLE users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    role user_role NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS users;
DROP TYPE IF EXISTS user_role;
DROP SEQUENCE IF EXISTS users_id_seq;