#!/bin/sh
set -eu

export PGHOST="${DB_HOST:?DB_HOST is required}"
export PGPORT="${DB_PORT:?DB_PORT is required}"
export PGDATABASE="${DB_NAME:?DB_NAME is required}"
export PGUSER="${DB_USER:?DB_USER is required}"
export PGPASSWORD="${DB_PASSWORD:?DB_PASSWORD is required}"
export PGSSLMODE="${DB_SSLMODE:-disable}"

psql -v ON_ERROR_STOP=1 -f /app/db/schema.sql
unset PGPASSWORD

exec /app/dc-vnb
