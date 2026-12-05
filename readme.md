# Vial

> **Vial is a fork of [Beszel](https://github.com/henrygd/beszel)** by [henrygd](https://github.com/henrygd).
> It tracks upstream `main` and adds fixes and features from open Beszel pull requests and issues that
> have not (yet) landed upstream. All credit for the original project goes to Beszel and its contributors.

[![CI](https://github.com/mleczakm/vial/actions/workflows/ci.yml/badge.svg)](https://github.com/mleczakm/vial/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mleczakm/vial?color=%239944ee)](https://github.com/mleczakm/vial/releases)
[![MIT license](https://img.shields.io/github/license/mleczakm/vial?color=%239944ee)](LICENSE)
[![Support](https://img.shields.io/badge/support-suppi.pl-ff5e5b)](https://suppi.pl/mleczakm)

![Vial dashboard](supplemental/screenshots/dashboard.png)

## About Vial

Vial is a lightweight server monitoring platform that includes Docker statistics, historical data, and alert functions.

It has a friendly web interface, simple configuration, and is ready to use out of the box. It supports automatic backup, multi-user, OAuth authentication, and API access.

What Vial carries on top of Beszel is listed in [VIAL.md](VIAL.md).

## Migrating from Beszel

**Migration is 1:1.** Swap the image or binary and keep your volumes, environment and settings:

| | Beszel | Vial |
| --- | --- | --- |
| Hub image | `henrygd/beszel` | `ghcr.io/mleczakm/vial` |
| Agent image | `henrygd/beszel-agent` | `ghcr.io/mleczakm/vial-agent` |
| Agent variants | `:alpine`, `-nvidia`, `-nvidia:slim`, `-intel` | `ghcr.io/mleczakm/vial-agent:alpine`, `vial-agent-nvidia`, `vial-agent-nvidia:slim`, `vial-agent-intel` |
| Binaries | `beszel`, `beszel-agent` | `vial`, `vial-agent` ([releases](https://github.com/mleczakm/vial/releases)) |

What stays compatible:

- **Data.** The hub uses `vial_data`, but keeps using an existing `beszel_data` that holds a database
  (`/beszel_data` in Docker), so mounting your old volume just works. The agent likewise keeps using an
  existing `/var/lib/beszel-agent` (or `~/.config/beszel`) so its identity is unchanged.
- **Environment variables.** `VIAL_HUB_*` / `VIAL_AGENT_*` are read first, then the existing
  `BESZEL_HUB_*` / `BESZEL_AGENT_*` and unprefixed names (`KEY`, `TOKEN`, `HUB_URL`, ...).
- **Protocol.** A Vial hub accepts Beszel agents, so you can upgrade the hub first and the agents later.
  Vial agents identify themselves with an `X-Vial` header, so in WebSocket mode they need a Vial hub
  (SSH mode still works with either).
- **Database schema.** Beszel's migrations run unchanged, so users, systems, alerts and history carry over.

`vial update` / `vial-agent update` update from [Vial releases](https://github.com/mleczakm/vial/releases).

## Features

- **Lightweight**: Smaller and less resource-intensive than leading solutions.
- **Simple**: Easy setup with little manual configuration required.
- **Alerts**: Configurable alerts for most metrics. Supports many notification services.
- **Docker stats**: Tracks CPU, memory, and network usage history for each container.
- **Network monitoring**: Monitor response time and interruptions directly from agents.
- **S.M.A.R.T.**: Disk health data and notifications on drive failure.
- **Multi-user**: Users manage their own systems. Admins can share systems across users.
- **OAuth / OIDC**: Supports many OAuth2 providers. Password auth can be disabled.
- **Automatic backups**: Save to and restore from disk or S3-compatible storage.

## Architecture

Vial consists of two main components: the **hub** and the **agent**.

- **Hub**: A web application built on [PocketBase](https://pocketbase.io/) that provides a dashboard for viewing and managing connected systems.
- **Agent**: Runs on each system you want to monitor and communicates system metrics to the hub.

## Getting started

Docker Compose examples for the [hub](supplemental/docker/hub/docker-compose.yml),
the [agent](supplemental/docker/agent/docker-compose.yml) and
[both on one machine](supplemental/docker/same-system/docker-compose.yml) are in `supplemental/docker`.
The hub's **Add System** dialog generates the agent command for you.

Binary install (Linux / FreeBSD):

```bash
curl -sL https://raw.githubusercontent.com/mleczakm/vial/main/supplemental/scripts/install-agent.sh -o /tmp/install-agent.sh && chmod +x /tmp/install-agent.sh && /tmp/install-agent.sh --help
```

Beszel's documentation at [beszel.dev](https://beszel.dev) applies to Vial: substitute the image and binary names from the table above.

## Screenshots

![Dashboard](supplemental/screenshots/dashboard.png)
![System page](supplemental/screenshots/system.png)
![Notification settings](supplemental/screenshots/settings-notifications.png)

## Supported metrics

- **CPU usage** - Host system and Docker / Podman containers.
- **Memory usage** - Host system and containers. Includes swap and ZFS ARC. Correct inside LXC / Proxmox guests.
- **Disk usage** - Host system. Supports multiple partitions and devices.
- **Disk I/O** - Host system. Supports multiple partitions and devices.
- **Network usage** - Host system and containers.
- **Load average** - Host system.
- **Temperature** - Host system sensors.
- **Fan speed** - Host system sensors (Linux, via `/sys/class/hwmon`).
- **GPU usage / power draw** - Nvidia, AMD, and Intel.
- **Battery charge** - Host system and some peripherals.
- **Containers** - Status and metrics of all running Docker / Podman containers.
- **S.M.A.R.T.** - Host system disk health (includes eMMC wear/EOL and Linux mdraid array health via sysfs when available).
- **ZFS** - Pool capacity, usage, health, I/O throughput, scrub status, and per-dataset usage.
- **Proxmox VE** - Guest status and metrics.

## Help and discussion

Vial-specific bugs and requests go to [Vial issues](https://github.com/mleczakm/vial/issues).
If a problem also happens on Beszel, please report it [upstream](https://github.com/henrygd/beszel/issues) as well.

## Support

If Vial is useful to you, you can support its development at [suppi.pl/mleczakm](https://suppi.pl/mleczakm).
Please consider supporting [Beszel](https://github.com/henrygd/beszel) too: Vial would not exist without it.

## License

Vial is licensed under the MIT License, like Beszel. See the [LICENSE](LICENSE) file for more details.
