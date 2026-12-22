# What is Vial?

Vial is a lightweight server monitoring platform that includes Docker statistics, historical data, and alert functions.

It has a friendly web interface, simple configuration, and is ready to use out of the box. It supports automatic backup, multi-user, OAuth authentication, and API access.

Vial is a fork of [Beszel](https://github.com/henrygd/beszel) by [henrygd](https://github.com/henrygd).
It tracks Beszel's `main` branch and adds fixes and features from open Beszel pull requests and issues;
the full list is in [VIAL.md](https://github.com/mleczakm/vial/blob/main/VIAL.md).
All credit for the original project goes to Beszel and its contributors.

<div style="display: flex; flex-wrap: wrap; gap: .5em; margin: 1.6em 0 -.3em">
  <a href="https://github.com/mleczakm/vial/releases" target="_blank">
    <img height="20" src="https://img.shields.io/github/v/release/mleczakm/vial?color=%2324eb5c" alt="Latest release" />
  </a>
  <a href="https://github.com/mleczakm/vial/blob/main/LICENSE" target="_blank">
    <img height="20" src="https://img.shields.io/github/license/mleczakm/vial?color=%239944ee" alt="MIT license" />
  </a>
  <a href="https://suppi.pl/mleczakm" target="_blank">
    <img height="20" src="https://img.shields.io/badge/support-suppi.pl-ff5e5b" alt="Support Vial" />
  </a>
</div>

## Migrating from Beszel

Migration is 1:1: swap the image or binary and keep your volumes, environment and settings.

| | Beszel | Vial |
| --- | --- | --- |
| Hub image | `henrygd/beszel` | `ghcr.io/mleczakm/vial` |
| Agent image | `henrygd/beszel-agent` | `ghcr.io/mleczakm/vial-agent` |
| Agent variants | `:alpine`, `-nvidia`, `-nvidia:slim`, `-intel` | `vial-agent:alpine`, `vial-agent-nvidia`, `vial-agent-nvidia:slim`, `vial-agent-intel` |
| Binaries | `beszel`, `beszel-agent` | `vial`, `vial-agent` |

- **Data.** The hub uses `vial_data`, but keeps using an existing `beszel_data` that holds a database
  (`/beszel_data` in Docker), so mounting your old volume works unchanged. The agent likewise keeps using
  an existing `/var/lib/beszel-agent` (or `~/.config/beszel`), so the hub still recognises it.
- **Environment variables.** `VIAL_HUB_*` / `VIAL_AGENT_*` are read first, then `BESZEL_HUB_*` /
  `BESZEL_AGENT_*`, then the unprefixed names (`KEY`, `TOKEN`, `HUB_URL`, ...).
- **Protocol.** A Vial hub accepts Beszel agents, so upgrade the hub first and agents at your own pace.
  Vial agents identify themselves with an `X-Vial` header, so in WebSocket mode they need a Vial hub.
- **Database.** Beszel's migrations run unchanged; users, systems, alerts and history carry over.

For example, in Docker Compose only the `image` changes:

```yaml
services:
  beszel:
    image: ghcr.io/mleczakm/vial # was henrygd/beszel
    volumes:
      - ./beszel_data:/beszel_data
  beszel-agent:
    image: ghcr.io/mleczakm/vial-agent # was henrygd/beszel-agent
    volumes:
      - ./beszel_agent_data:/var/lib/beszel-agent
```

## Features

- **Lightweight**: Smaller and less resource-intensive than leading solutions.
- **Simple**: Easy setup with little manual configuration required.
- **Alerts**: Configurable alerts for most metrics. Supports many notification services.
- **[Security Alerts](./security-alerts.md)** detect suspicious logins, web attacks and miner activity. Enable scanning per system and check log coverage on its detail page.
- **Docker stats**: Tracks CPU, memory, and network usage history for each container.
- **Network monitoring**: Monitor response time and interruptions directly from agents.
- **S.M.A.R.T.**: Disk health data and notifications on drive failure.
- **Multi-user**: Users manage their own systems. Admins can share systems across users.
- **OAuth / OIDC**: Supports many OAuth2 providers. Password auth can be disabled.
- **Automatic backups**: Save to and restore from disk or S3-compatible storage.
<!-- - **REST API**: Use or update your data in your own scripts and applications. -->

## Architecture

Vial consists of two main components: the **hub** and the **agent**.

- **Hub**: A web application built on [PocketBase](https://pocketbase.io/) that provides a dashboard for viewing and managing connected systems.
- **Agent**: Runs on each system you want to monitor and communicates system metrics to the hub.

## Screenshots

<div style="display: grid; gap: 15px;">
  <a href="/vial/image/dashboard.png" target="_blank">
    <img src="/image/dashboard.png" alt="Dashboard page showing multiple connected systems" /> 
  </a>
  <a href="/vial/image/system-full.png" target="_blank">
    <img src="/image/system-full.png" alt="System page showing detailed metrics" /> 
  </a>
  <!-- [![Alerts](/image/alerts.png)](/image/alerts.png) -->
  <a href="/vial/image/settings-notifications.png" target="_blank">
    <img src="/image/settings-notifications.png" alt="Notification Settings page" /> 
  </a>
</div>

## Supported metrics

- **CPU usage** - Host system and Docker / Podman containers.
- **Memory usage** - Host system and containers. Includes swap and ZFS ARC.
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
- **Network monitors** - ICMP, TCP, HTTP, and DNS response time and packet loss, probed from the agent. See [Network Monitoring](./network-monitors).
