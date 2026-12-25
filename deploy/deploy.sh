#!/usr/bin/env bash
# Build Linux binaries, upload them and restart the service.
# Run from the repo root in Git Bash. Pass --seed to (re)load the database.
set -euo pipefail
host=arch-vps-public
app=/data/apps/santrilink
tmp="$(mktemp -d)"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$tmp/santrilink" ./cmd/santrilink
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$tmp/santrilink-seed" ./cmd/seed
ssh "$host" "mkdir -p $app"
scp "$tmp/santrilink" "$host:$app/santrilink.new"
scp "$tmp/santrilink-seed" "$host:$app/"
rm -rf "$tmp"
ssh "$host" "mv $app/santrilink.new $app/santrilink && chmod 755 $app/santrilink $app/santrilink-seed"
if [ "${1:-}" = "--seed" ]; then
  scp deploy/setup-db.sh "$host:/tmp/santrilink-setup-db.sh"
  ssh "$host" "bash /tmp/santrilink-setup-db.sh; rm -f /tmp/santrilink-setup-db.sh"
fi
ssh -t "$host" "sudo systemctl restart santrilink" || echo "restart skipped (unit not installed yet?)"
curl -s -o /dev/null -w "https://santrilink.scripta.web.id/ %{http_code}\n" "https://santrilink.scripta.web.id/"
