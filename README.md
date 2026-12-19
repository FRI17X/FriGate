# FriGate

**[English](README.md) · [简体中文](README.zh-CN.md)**

One pass, any network. Self-service IP allowlisting for Alibaba Cloud ECS.

[Interactive demo](https://frigate.fri17.me/) · [Download](https://github.com/FRI17X/FriGate/releases/latest) · [Deployment guide](QUICKSTART.md) · [Privacy & security](SECURITY.md) · [MIT](LICENSE)

An administrator picks the security group, TCP ports and duration. A teammate binds a pass to their browser once. When their public IP changes, they can replace the old rule without waiting for an administrator or signing in to Alibaba Cloud.

## Try it locally

1. [Download a release](https://github.com/FRI17X/FriGate/releases/latest) for Linux, macOS or Windows. Verify its SHA-256 checksum and extract it into a writable folder.
2. Run `./frigate` from that folder, or `.\frigate.exe` in Windows PowerShell. The web UI is embedded. No Docker, external database or language runtime required.
3. Open [Admin](http://127.0.0.1:17817/admin), set a password and create a resource and invitation. Redeem it in the [member portal](http://127.0.0.1:17817/). Start in simulation mode with no cloud credentials.

Prefer containers? [Load the prebuilt Docker image or build from source](QUICKSTART.md#docker).

## What happens when a network changes?

| Time | Member action | Temporary rule |
| --- | --- | --- |
| 10:00 | Request eight hours on TCP 8080 | Office IP allowed until 18:00 |
| 14:00 | Switch to home Wi-Fi and update IP | Old rule removed, home IP allowed until 18:00 |
| 18:00 | No action needed | FriGate removes its temporary rule |

- Invitations expire after 24 hours. A bound browser pass lasts 90 days. A single grant lasts 1 minute to 7 days.
- FriGate manages security group rules. SSH, database and application traffic goes directly to your server.
- Devices behind the same public IP may share network access. Keep authentication enabled on the target service.
- Cleanup requires FriGate to be online with working cloud permissions. Check outstanding rules before stopping or upgrading.

For team access, [configure HTTPS, a trusted reverse proxy and scoped RAM permissions](QUICKSTART.md#team-deployment). The application interface is currently in Simplified Chinese.

Report security issues privately to **fri17.me@gmail.com**. Please redact credentials, addresses and cloud identifiers.
