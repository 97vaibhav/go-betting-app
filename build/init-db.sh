#!/bin/bash
set -e

# Each service owns its own database (DDD bounded contexts).
# The default database (identity_db) is created by POSTGRES_DB env var;
# this script creates the remaining three.

for db in odds_db betting_db wallet_db; do
  echo "Creating database: $db"
  psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    CREATE DATABASE $db OWNER $POSTGRES_USER;
EOSQL
done

echo "All databases created successfully."
