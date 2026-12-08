# texd — production deployment runbook

This document covers building, releasing, and deploying texd to a single
bare-metal **AlmaLinux** server, with **no reverse proxy** (texd terminates TLS
directly) and **no orchestrator**. Both **binary + systemd** and **Docker**
packaging are provided, and both **push** and **pull** deployment are wired so
you can compare them.

## Architecture

```
GitHub (push to main / tag)
   │
   ├─ CI            : vet + test on every push/PR            (.github/workflows/ci.yml)
   ├─ Release       : cross-compile + GitHub Release + GHCR  (.github/workflows/release.yml)
   │                    (linux/amd64, linux/arm64)
   ├─ Deploy (push) : build → SSH → scp → install.sh          (.github/workflows/deploy-push.yml)
   └─ Deploy (pull) : server runs pull-deploy.sh              (deploy/pull-deploy.sh)

Server (AlmaLinux):
   /opt/texd/current            → symlink to active release
   /opt/texd/releases/<ver>/texd → immutable release binaries (rollback targets)
   /var/lib/texd                → SQLite DB + assets/ + certs/ (never touched by deploys)
   /opt/texd/install.sh         → symlink swap + restart + health-check + rollback
   /opt/texd/pull-deploy.sh     → download release + install
   /opt/texd/backup.sh          → nightly backup
   systemd: texd.service
```

## Prerequisites

- AlmaLinux server (SELinux enabled by default — see below).
- `curl`, `tar`, `sqlite` on the server (installed by `setup-server.sh`).
- A domain name with an A record pointing at the server (required for autocert).
- Ports 80 and 443 open (firewall + any cloud security group).

## Repo secrets (for push deploy)

Push deploy needs these GitHub **repository secrets**:

| Secret | Value |
|---|---|
| `DEPLOY_HOST` | server IP or hostname |
| `DEPLOY_USER` | the SSH user that runs the deploy (see below) |
| `DEPLOY_SSH_KEY` | private key of the deploy user |

The deploy user needs passwordless `sudo` for just the one command. Create a
dedicated user (not root) and add to `/etc/sudoers.d/texd-deploy`:

```
deployuser ALL=(root) NOPASSWD: /opt/texd/install.sh
```

In `~/.ssh/authorized_keys` for that user, restrict the key:

```
command="",no-port-forwarding,no-X11-forwarding,no-agent-forwarding,no-pty ssh-ed25519 AAAA... deploy
```

This is why **push is riskier on a *public* GitHub**: the CI holds a key that
can reach your server. Scope that key tightly (single user, single forced
command, no shell).

## 1. Provision the server (once)

Copy the `deploy/` directory to the server (scp or `git clone`), then:

```bash
sudo ./deploy/setup-server.sh
```

This creates the `texd` user, directories, installs the deploy scripts, the
systemd unit, the env file, the backup cron, and opens ports 80/443.

## 2. Configure

```bash
sudo vi /etc/texd/texd.env
```

Set `TEXD_DOMAIN` (required). For autocert it must be `https://<your-domain>`.

## 3. Deploy — choose push or pull

### Push (GitHub → server)

1. Add the three secrets above.
2. Push a tag: `git tag v1.0.0 && git push origin v1.0.0` — the Release workflow
   builds the artifacts, and the Deploy workflow SSHs in and runs `install.sh`.
   You can also trigger it manually from the Actions tab (`workflow_dispatch`).

### Pull (server → GitHub)

The server pulls the release itself; GitHub holds no server credentials.

```bash
sudo /opt/texd/pull-deploy.sh            # latest release
sudo /opt/texd/pull-deploy.sh v1.0.0     # a specific tag
```

Requires the repo to be public, or set `TEXD_GITHUB_TOKEN` for a private repo.
You can also run this on a timer (a systemd timer or cron) to auto-update.

### First deploy — enable the service

```bash
sudo systemctl enable --now texd
systemctl status texd
curl -k https://127.0.0.1:443/healthz    # adjust per TEXD_HEALTH_URL
```

### Push vs pull — comparison

| | Push | Pull |
|---|---|---|
| Who initiates | GitHub Actions | your server |
| GitHub holds server creds | yes (SSH key) | no |
| Simplicity | one workflow | one script + optional timer |
| Security on public GitHub | scoped key required | stronger (no inbound access) |
| Best for | CI-driven, self-hosted GitHub/GitLab | public GitHub, or you prefer to control upgrades |

**Recommendation:** for a publicly-hosted repo, use **pull** (your instinct is
right). Keep push for when you move to self-hosted GitHub/GitLab, where the
trust boundary is different.

## 4. Docker (alternative packaging)

The Release workflow also pushes an image to `ghcr.io/<owner>/texd`. The image
is based on `gcr.io/distroless/static-debian12` — CA certificates and tzdata
included (required for autocert), **no shell and no package manager** — and runs
as the non-root user `65532`.

```bash
# on the server
docker login ghcr.io -u <owner> -p <token>   # or make the GHCR package public
mkdir -p /srv/texd && cd /srv/texd
mkdir -p data && chown 65532:65532 data       # data dir must be writable by the nonroot user
# edit TEXD_DOMAIN in docker-compose.yml
docker compose up -d
```

Data lives in `./data` (bind-mounted as `/data`). Docker's default
`CAP_NET_BIND_SERVICE` lets the non-root process bind 80/443.

Because the image has no shell, you cannot `docker exec -it … sh` into it —
observe via `docker logs` and the `/healthz` endpoint instead.

## 5. Backups

`deploy/backup.sh` runs nightly (cron at 02:30) and writes to `/var/backups/texd/`:

- `texd-<date>.db` — online SQLite backup via `sqlite3 ".backup"` (safe on WAL).
- `assets-<date>.tar.gz` — uploaded images.

14-day retention by default (`TEXD_BACKUP_RETENTION_DAYS`). **Also copy backups
off-box** — a nightly `rsync`/`rclone` to another host or object storage, since
a server failure takes local backups with it.

### Restore

```bash
systemctl stop texd
cp /var/backups/texd/texd-<date>.db /var/lib/texd/texd.db
tar -xzf /var/backups/texd/assets-<date>.tar.gz -C /var/lib/texd
systemctl start texd
```

## 6. Rollback

Deploys keep every release in `/opt/texd/releases/`. To roll back to a previous
version without touching data:

```bash
sudo ln -sfn /opt/texd/releases/v1.0.0 /opt/texd/current
sudo systemctl restart texd
```

`install.sh` does this automatically if the health check fails.

## 7. Operations

```bash
journalctl -u texd -f                 # logs
systemctl status texd                 # status
curl -s https://<domain>/healthz      # liveness + version  {"status":"ok","version":"v1.0.0"}
/opt/texd/current/texd --version      # local binary version
```

`/healthz` returns the build version, so you can always confirm *which* build is
running.

## 8. AlmaLinux / SELinux notes

SELinux is enforcing on AlmaLinux. Two things can bite:

1. **Binding 80/443 as non-root** — handled by `AmbientCapabilities=CAP_NET_BIND_SERVICE`
   in the unit. If SELinux still denies it (AVC denials in
   `ausearch -m avc -ts recent`), the standard fix is to label the binary as a
   web server type:

   ```bash
   sudo semanage fcontext -a -t httpd_exec_t /opt/texd/current/texd
   sudo restorecon -Rv /opt/texd
   ```

   (Exact policy behavior varies by AlmaLinux minor version — verify on the box.)

2. **Health-check URL for autocert** — with TLS, `/healthz` is only served for
   your domain (autocert's `HostPolicy` rejects other SNI names). Set:

   ```bash
   TEXD_HEALTH_URL=https://<your-domain>/healthz
   ```

   and make sure the domain resolves from the server (an `/etc/hosts` entry
   pointing the domain at `127.0.0.1` works if hairpin NAT is a problem). The
   default is `http://127.0.0.1:8080/healthz` for HTTP mode.

## 9. Versioning summary

- Binary version is stamped at build time via
  `-ldflags "-X github.com/nkrasnov/texd/internal/app.Version=<v>"` and reported
  by `--version` and `/healthz`.
- Config precedence is **flag > environment variable > default**
  (`TEXD_ADDR`, `TEXD_DOMAIN`, `TEXD_TLS`, `TEXD_CERT_DIR`, `TEXD_DATA_DIR`).
- SIGTERM/SIGINT trigger a graceful `http.Server.Shutdown` (10s drain).

## Troubleshooting

- **`systemctl status texd` shows "failed"** → `journalctl -u texd -n 50`.
- **autocert can't get a cert** → port 80 reachable from the internet? A record
  correct? domain set in `/etc/texd/texd.env`?
- **health check fails after deploy** → `TEXD_HEALTH_URL` matches the TLS mode.
- **`docker compose` can't pull the image** → `docker login ghcr.io` or make the
  GHCR package public.
