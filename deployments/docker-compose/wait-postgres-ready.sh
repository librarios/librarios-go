#!/bin/bash

set -e

SCRIPTPATH="$(
  cd "$(dirname "$0")" >/dev/null 2>&1 || exit
  pwd -P
)"
cd "$SCRIPTPATH" || exit

# shellcheck disable=SC1091
source .env

DATABASE=$1

if [[ "$DATABASE" == "" ]]; then
  DATABASE=$POSTGRES_DB
fi

export PGPASSWORD=$POSTGRES_PASSWORD

until docker compose exec postgres psql -U "$POSTGRES_USER" -w "$DATABASE" -c "SELECT 1;" >/dev/null 2>&1; do
  echo "waiting for Postgres '$DATABASE' to be ready..."
  sleep 2
done
