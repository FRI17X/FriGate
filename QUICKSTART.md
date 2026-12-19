# FriGate deployment guide

**English · [简体中文](QUICKSTART.zh-CN.md)**

## Single binary

Choose a [release archive](https://github.com/FRI17X/FriGate/releases/latest) for your operating system. On Linux and macOS, `uname -m` reports x86_64 for amd64 and arm64 or aarch64 for arm64. Windows builds target x64.

Compare the archive against the release's SHA256SUMS using `shasum -a 256 FILE` or PowerShell's `Get-FileHash FILE`. Binaries are not code-signed or Apple-notarized.

Extract into a private, writable directory. Run `./frigate` or `.\frigate.exe` from there. Keep the terminal open. Windows does not support installation-key-based storage of cloud credentials because POSIX permissions cannot be verified.

1. Visit [Admin](http://127.0.0.1:17817/admin) and set a password of at least 12 characters.
2. Under 资源管理, add a test resource with TCP port 8080. Under 通行证, enter a pseudonym, select the resource and set a duration. Copy the one-time invitation.
3. Open the [member portal](http://127.0.0.1:17817/) in a regular browser profile, bind the pass and click 一键授权. With no cloud configuration, the example uses simulated rules.
4. Press Ctrl+C to stop. Restart from the same directory to reuse data/frigate.json. Never expose local mode directly to the internet.

## Docker

For a local trial with Docker running Linux containers on x86-64, download **FriGate-v1.1.1-docker-amd64.tar.gz** and verify its checksum. Keep the image archive compressed.

```sh
docker load -i FriGate-v1.1.1-docker-amd64.tar.gz
docker run --rm -p 127.0.0.1:17817:17817 -v frigate-demo:/app/data fri17x/frigate:1.1.1
```

The named volume persists across restarts. Use the same local URLs above. On other architectures, build with `docker compose up --build` from the repository root. Container egress can differ from the host.

## Team deployment

Use a fresh Linux server with systemd and a local Nginx HTTPS endpoint. Start with an empty state directory. Check that the service and user names are unused. Initialize over loopback **before** enabling a reverse proxy.

```sh
sudo useradd --system --user-group --home-dir /var/lib/frigate --shell /usr/sbin/nologin frigate
sudo install -m 755 frigate /usr/local/bin/frigate
sudo install -d -m 700 -o frigate -g frigate /var/lib/frigate
sudo install -d -m 750 -o root -g frigate /etc/frigate
sudo sh -c 'set -Ce; umask 077; head -c 32 /dev/urandom > /etc/frigate/installation.key'
sudo chgrp frigate /etc/frigate/installation.key
sudo chmod 640 /etc/frigate/installation.key
sudo -u frigate sh -c 'cd /var/lib/frigate && exec /usr/local/bin/frigate'
```

From your workstation, run `ssh -N -L 17817:127.0.0.1:17817 user@server`. Initialize the password at the local admin URL above. Stop the tunnel and temporary server. Replace gate.example.org with your HTTPS host, without a path or trailing slash.

```sh
sed 's|https://example.com|https://gate.example.org|' deploy/frigate.service | sudo tee /etc/systemd/system/frigate.service >/dev/null
sudo install -m 644 deploy/gate.conf /etc/nginx/frigate-gate.conf
sudo systemctl daemon-reload
sudo systemctl enable --now frigate
sudo systemctl is-active frigate
```

Include `include /etc/nginx/frigate-gate.conf;` inside the HTTPS server block. Run `sudo nginx -t && sudo systemctl reload nginx`. Keep port 17817 private. This example expects Nginx to receive visitor connections directly. An upstream proxy or CDN can substitute its own IP.

- Admin: `https://gate.example.org/gate/admin`
- Member: `https://gate.example.org/gate/`
- Optional: set FRIGATE_ADMIN_ORIGIN to a separate HTTPS origin. Both proxies must overwrite X-FriGate-Site with their own exact origin. Keep the member origin unchanged. Only the admin origin should serve /gate/admin, /gate/api/session and /gate/api/admin/. Both serve static assets.

## Live rules

Prefer an ECS RAM role. For a dedicated test group, grant ecs:DescribeSecurityGroups, ecs:DescribeSecurityGroupAttribute, ecs:AuthorizeSecurityGroup and ecs:RevokeSecurityGroup. Scope write access to that group. Never use a root access key.

In 阿里云连接 select the region and credentials, query groups, then enable live rules for the test group. An existing simulated pass stays simulated. Issue a new one-minute pass and verify both creation and removal in the cloud console. Keep FriGate running and authorized for cleanup. Investigate externally modified rules manually.

## Upgrade and backup

Back up the state file and installation key separately. Stop the single service instance, replace the executable and restart with the original working directory and configuration. Do not reinitialize. For v0.7 only, run `python3 tools/migrate_v07.py` once while stopped. Keep the old database for rollback.

## Source build

Use Go 1.24+, Node.js 22.12+ and pnpm 10.

```sh
(cd web && pnpm install --frozen-lockfile && pnpm build)
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o frigate .
```
