#!/usr/bin/env bash
# Runs as admin (docker group). Creates the SantriLink Postgres container,
# loads the demo seed and writes the service env file. Passwords are made here.
set -euo pipefail
app=/data/apps/santrilink
mkdir -p "$app"
cd "$app"
chmod 755 santrilink santrilink-seed

if [ ! -f owner.env ]; then
  umask 077
  printf 'PGPASS_OWNER=%s\nPGPASS_APP=%s\n' "$(openssl rand -hex 24)" "$(openssl rand -hex 24)" > owner.env
fi
. ./owner.env

if ! docker inspect santrilink-postgres >/dev/null 2>&1; then
  docker run -d --name santrilink-postgres --restart unless-stopped \
    -p 127.0.0.1:54329:5432 \
    -e POSTGRES_USER=santrilink -e POSTGRES_DB=santrilink \
    -e POSTGRES_PASSWORD="$PGPASS_OWNER" \
    -v santrilink-pgdata:/var/lib/postgresql \
    postgres:18-alpine >/dev/null
fi
for i in $(seq 1 60); do
  docker exec santrilink-postgres pg_isready -U santrilink -d santrilink >/dev/null 2>&1 && break
  sleep 1
done

export SANTRILINK_PASS_KEY="$app/pass.key"
SANTRILINK_DB_OWNER="postgres://santrilink:${PGPASS_OWNER}@127.0.0.1:54329/santrilink?sslmode=disable" ./santrilink-seed
docker exec -i santrilink-postgres psql -q -U santrilink -d santrilink \
  -c "alter role santrilink_app password '${PGPASS_APP}'"

umask 077
cat > santrilink.env <<EOF
SANTRILINK_ADDR=127.0.0.1:8790
SANTRILINK_DB=postgres://santrilink_app:${PGPASS_APP}@127.0.0.1:54329/santrilink?sslmode=disable
SANTRILINK_PASS_KEY=$app/pass.key
EOF
echo "santrilink db ready"
