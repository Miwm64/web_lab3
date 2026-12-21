#!/bin/sh
set -eu

: "${POSTGRES_DB:?POSTGRES_DB is required}"
: "${POSTGRES_USER:?POSTGRES_USER is required}"
: "${POSTGRES_PASSWORD:?POSTGRES_PASSWORD is required}"
: "${LAB4_DB_USER:?LAB4_DB_USER is required}"
: "${LAB4_DB_PASSWORD:?LAB4_DB_PASSWORD is required}"

PGHOST="${PGHOST:-postgres}" PGDATABASE="$POSTGRES_DB" PGUSER="$POSTGRES_USER" PGPASSWORD="$POSTGRES_PASSWORD" \
    exec psql -X -v ON_ERROR_STOP=1 --single-transaction --file=- <<'SQL'
\getenv lab4_user LAB4_DB_USER
\getenv lab4_password LAB4_DB_PASSWORD

SELECT EXISTS (
    SELECT 1
    FROM pg_roles
    WHERE rolname = :'lab4_user'::name
      AND (rolname IN (current_user, session_user)
           OR rolsuper OR rolcreatedb OR rolcreaterole OR rolreplication OR rolbypassrls)
) AS privileged_role
\gset
\if :privileged_role
DO $$ BEGIN
    RAISE EXCEPTION 'LAB4_DB_USER must be a dedicated application role';
END $$;
\endif

SELECT format('CREATE ROLE %I', :'lab4_user')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'lab4_user'::name)
\gexec

SELECT format('ALTER ROLE %I LOGIN PASSWORD %L', :'lab4_user', :'lab4_password')
\gexec

GRANT USAGE ON SCHEMA lab4 TO :"lab4_user";
GRANT SELECT, INSERT, UPDATE ON lab4.report_state TO :"lab4_user";
GRANT SELECT, INSERT, DELETE ON lab4.reports TO :"lab4_user";
GRANT SELECT, INSERT ON lab4.report_points TO :"lab4_user";
SQL
