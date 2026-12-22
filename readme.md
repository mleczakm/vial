# Vial

> **Vial** is a lightweight server monitoring hub with a friendly web UI, built as a fork of
> [Beszel](https://github.com/henrygd/beszel). It adds fixes and features from open Beszel pull requests and
> issues. Full documentation: **[mleczakm.github.io/vial](https://mleczakm.github.io/vial/)**.

[![CI](https://github.com/mleczakm/vial/actions/workflows/ci.yml/badge.svg)](https://github.com/mleczakm/vial/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mleczakm/vial?color=%239944ee)](https://github.com/mleczakm/vial/releases)
[![MIT license](https://img.shields.io/github/license/mleczakm/vial?color=%239944ee)](LICENSE)
[![Docs](https://img.shields.io/badge/docs-mleczakm.github.io%2Fvial-24eb5c)](https://mleczakm.github.io/vial/)
[![Support](https://img.shields.io/badge/support-suppi.pl-ff5e5b)](https://suppi.pl/mleczakm)

![Vial dashboard](supplemental/screenshots/dashboard.png)

## About Vial

Vial is a lightweight server monitoring platform that includes Docker statistics, historical data, and alert functions.

It has a friendly web interface, simple configuration, and is ready to use out of the box. It supports automatic backup, multi-user, OAuth authentication, and API access.

- [What is Vial?](https://mleczakm.github.io/vial/guide/what-is-vial) · [Getting started](https://mleczakm.github.io/vial/guide/getting-started) · [Hub installation](https://mleczakm.github.io/vial/guide/hub-installation) · [Agent installation](https://mleczakm.github.io/vial/guide/agent-installation)
- [Environment variables](https://mleczakm.github.io/vial/guide/environment-variables) · [REST API](https://mleczakm.github.io/vial/guide/rest-api) · [Security](https://mleczakm.github.io/vial/guide/security) · [Common issues](https://mleczakm.github.io/vial/guide/common-issues)
- What Vial carries on top of upstream is listed in [VIAL.md](VIAL.md) and in every [release](https://github.com/mleczakm/vial/releases).

## Migrating from Beszel

**Migration is 1:1** ([migration guide](https://mleczakm.github.io/vial/guide/what-is-vial)). Swap the image or binary and keep your volumes, environment and settings:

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
- **Security alerts**: Detects brute force, scans and possible break-ins from container and login logs. [Read more](docs/en/guide/security-alerts.md).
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

Follow the [getting started guide](https://mleczakm.github.io/vial/guide/getting-started), or jump straight to
[hub installation](https://mleczakm.github.io/vial/guide/hub-installation) and [agent installation](https://mleczakm.github.io/vial/guide/agent-installation).
The hub's **Add System** dialog generates the agent command for you.

Docker Compose examples for the [hub](supplemental/docker/hub/docker-compose.yml),
the [agent](supplemental/docker/agent/docker-compose.yml) and
[both on one machine](supplemental/docker/same-system/docker-compose.yml) are in `supplemental/docker`.

Binary install (Linux / FreeBSD):

```bash
curl -sL https://raw.githubusercontent.com/mleczakm/vial/main/supplemental/scripts/install-agent.sh -o /tmp/install-agent.sh && chmod +x /tmp/install-agent.sh && /tmp/install-agent.sh --help
```

## Screenshots

![Dashboard](supplemental/screenshots/dashboard.png)
![System page](supplemental/screenshots/system.png)
![Notification settings](supplemental/screenshots/settings-notifications.png)

## Support

If Vial is useful to you, you can support its development at [suppi.pl/mleczakm](https://suppi.pl/mleczakm)
(see also [support development](https://mleczakm.github.io/vial/guide/support-development)).

## License

Vial is licensed under the MIT License. See the [LICENSE](LICENSE) file for more details. Vial builds on the work of Beszel and its contributors.
