# Deploy

SantriLink runs as one Go binary behind Caddy at https://santrilink.scripta.web.id, with Postgres 18 in its own Docker container.

The server is the SCRIPTA home box (Arch Linux) behind a Cloudflare Tunnel. Caddy listens on
`127.0.0.1:80` with one `http://:80` site; every demo host is a `handle` block in
`/etc/caddy/scripta-demos.caddy`, imported once into that site. The tunnel route for
`santrilink.scripta.web.id` points at `http://localhost:80`.

## Layout on the server

| Path | What |
|---|---|
| `/data/apps/santrilink/santrilink` | Server binary, built on Windows with `GOOS=linux` |
| `/data/apps/santrilink/santrilink-seed` | Migrations and the fixed demo data |
| `/data/apps/santrilink/santrilink.env` | Listen address and app-role URL (mode 600, written by `setup-db.sh`) |
| `/data/apps/santrilink/owner.env` | Owner and app-role passwords, generated on the server (mode 600) |
| `/data/apps/santrilink/pass.key` | Pass signing key, created by the seed |
| `santrilink-postgres` container | `postgres:18-alpine` on `127.0.0.1:54329`, volume `santrilink-pgdata`, restarts with Docker |
| `santrilink.service` | Runs the binary as `admin` on `127.0.0.1:8790`, enabled at boot |

The server connects as `santrilink_app`, which has no `BYPASSRLS`; the seed connects as the owner.
Passwords never leave the server.

## One-time setup

1. `bash deploy/deploy.sh --seed` uploads both binaries and runs `setup-db.sh` as `admin`
   (Docker group, no sudo): it starts the container, migrates, seeds and writes the env file.
2. As root: copy `deploy/santrilink.service` to `/etc/systemd/system/`, `systemctl enable --now santrilink`,
   add `deploy/Caddyfile.santrilink` to `/etc/caddy/scripta-demos.caddy`, `caddy validate`,
   `systemctl reload caddy`.

## Update

```bash
bash deploy/deploy.sh          # new binary, keeps the data
bash deploy/deploy.sh --seed   # also reruns migrations and the seed
```
