# Agent Installation

The agent can be installed via Docker / Podman, single binary file, or Home Assistant add-on.

::: tip
Check the [Getting Started](./getting-started.md) guide if you're setting up Vial for the first time.
:::

## Required variables

- `KEY`: The public key shown when adding a system in the Hub.
- `TOKEN`: Used to authenticate the agent (see `/settings/tokens`).
- `HUB_URL`: Used for outgoing WebSocket connection (not required for SSH connection).

> More information is available on the [Security](./security.md) and [Environment Variables](./environment-variables.md) pages.

## Using the Hub

The `docker-compose.yml` or binary install command is provided for copy/paste in the hub's web UI.

Click the **Add System** button to manually configure the agent, or use a universal token (`/settings/tokens`) to connect the agent without needing to set it up ahead of time.

<a href="/vial/image/add-system-install.png" target="_blank">
  <img src="/image/add-system-install.png" alt="Add system dialog" />
</a>

## Docker or Podman

::: tip
Preconfigured `docker-compose.yml` content can be copied the hub's web UI when adding a new system, so in most cases you do not need to set this up manually.
:::

::: code-group

```yaml [docker-compose.yml]
services:
  vial-agent:
    image: ghcr.io/mleczakm/vial-agent
    container_name: vial-agent
    restart: unless-stopped
    network_mode: host
    volumes:
      - ./vial_agent_data:/var/lib/vial-agent
      - /var/run/docker.sock:/var/run/docker.sock:ro
      # monitor other disks / partitions by mounting a folder in /extra-filesystems
      # - /mnt/disk1/.vial:/extra-filesystems/disk1:ro
    environment:
      LISTEN: 45876
      KEY: "<public key>"
      HUB_URL: "<hub url>"
      TOKEN: "<token>"
```

```bash [docker run]
docker run -d \
  --name vial-agent \
  --network host \
  --restart unless-stopped \
  -v /var/run/docker.sock:/var/run/docker.sock:ro \
  -e KEY="<public key>" \
  -e HUB_URL="<hub url>" \
  -e TOKEN="<token>" \
  -e LISTEN=45876 \
  ghcr.io/mleczakm/vial-agent:latest
```

```bash [podman run]
# Replace 1000 with your actual user ID if different.
podman run -d \
  --name vial-agent \
  --user 1000 \
  --network host \
  --restart unless-stopped \
  -v /run/user/1000/podman/podman.sock:/run/user/1000/podman/podman.sock:ro \
  -e KEY="<public key>" \
  -e HUB_URL="<hub url>" \
  -e TOKEN="<token>" \
  -e LISTEN=45876 \
  docker.io/henrygd/vial-agent:latest
```

:::

::: warning Rootless Docker / Podman
Rootless containers can't access most host-level resources. Container stats work with the [correct socket path and cgroup delegation](./common-issues.md#docker-stats-missing-with-rootless-agent), but temperature sensors, fans, battery, GPU, ZFS, S.M.A.R.T., and systemd service monitoring may be unavailable or require extra configuration.

If you need these metrics, consider running the [binary agent](#binary) as a systemd service instead.
:::

### Why host network mode?

The agent must use host network mode to access the host's network interface stats. This automatically exposes the port, so change the port using an environment variable if needed.

If you don't need host network stats, you can remove that line from the compose file and map the port manually.

### Connecting to a local agent

When connecting to a local agent, `localhost` will not work because the containers are in different networks. The recommended way to connect them is to use a unix socket.

<!-- @include: ./parts/hub-docker-instructions.md -->

## Binary

Vial is written in pure Go and can be easily compiled (or cross-compiled) if a prebuilt binary isn't available.

### 1. Install script (Linux, FreeBSD)

::: warning Root privileges required
The script needs root privileges to create a `vial` user and set up a service to keep the agent running after reboot. The agent process itself does not run as root.
:::

The script installs the latest binary and optionally enables automatic daily updates.

- `-k`: Public key (enclose in quotes; interactive if not provided)
- `-p`: Port or address (default: 45876)
- `-t`: Token (optional for backwards compatibility)
- `-url`: Hub URL (optional for backwards compatibility)
- `-v`: Version (default: latest)
- `-u`: Uninstall
- `--auto-update`: Enable or disable automatic daily updates (interactive if not provided)
- `--china-mirrors [url]`: Use a GitHub proxy you trust to resolve network issues in mainland China. Vial has no built-in mirror: pass a URL, and set `VIAL_MIRROR_HOST` for `vial-agent update`.
- `-h`: Show help

```bash
curl -sL https://raw.githubusercontent.com/mleczakm/vial/main/supplemental/scripts/install-agent.sh -o /tmp/install-agent.sh && chmod +x /tmp/install-agent.sh && /tmp/install-agent.sh
```

### 2. Manual download and start (Linux, FreeBSD, others)

::: details Click to expand/collapse

#### Download the binary

Download the latest binary from [releases](https://github.com/mleczakm/vial/releases) that matches your server's OS / architecture.

```bash
curl -sL "https://github.com/mleczakm/vial/releases/latest/download/vial-agent_$(uname -s)_$(uname -m | sed -e 's/x86_64/amd64/' -e 's/armv6l/arm/' -e 's/armv7l/arm/' -e 's/aarch64/arm64/').tar.gz" | tar -xz vial-agent
```

#### Start the agent

Use `-h` to see all available options.

```bash
./vial-agent -key "<public key>" -token "<token>" -url "<hub url>"
```

#### Update the agent

```bash
./vial-agent update
```

#### Create a service (optional)

If your system uses systemd, you can create a service to keep the agent running after reboot.

1. Create a service file in `/etc/systemd/system/vial-agent.service`. Replace the placeholder values (e.g., `<path-to-binary>`, `<public key>`) with your actual configuration. You can also use `KEY_FILE` and `TOKEN_FILE` to load secrets from protected files (see [issue #1627](https://github.com/henrygd/beszel/issues/1627)).

```ini
[Unit]
Description=Vial Agent Service
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=<path-to-binary>/vial-agent
Environment="LISTEN=45876"
Environment="KEY=<public key>"
Environment="TOKEN=<token>"
Environment="HUB_URL=<hub url>"
# Environment="EXTRA_FILESYSTEMS=sdb"
Restart=on-failure
RestartSec=5
StateDirectory=vial-agent

# Security/sandboxing settings
KeyringMode=private
LockPersonality=yes
NoNewPrivileges=yes
ProtectClock=yes
ProtectHome=read-only
ProtectHostname=yes
ProtectKernelLogs=yes
ProtectSystem=strict
RemoveIPC=yes
RestrictSUIDSGID=true

[Install]
WantedBy=multi-user.target
```

2. Enable and start the service.

```bash
sudo systemctl daemon-reload
sudo systemctl enable vial-agent.service
sudo systemctl start vial-agent.service
```

:::

### 3. Manual compile and start (any platform)

:::: details Click to expand/collapse

#### Compile

See [Compiling](./compiling.md) for information on how to compile the agent yourself.

#### Start the agent

Use `-h` to see all available options.

```bash
./vial-agent -key "<public key>" -token "<token>" -url "<hub url>"
```

#### Update the agent

```bash
./vial-agent update
```

#### Create a service (optional)

If your system uses systemd, you can create a service to keep the agent running after reboot.

1. Create a service file in `/etc/systemd/system/vial-agent.service`. Replace the placeholder values (e.g., `<path-to-binary>`, `<public key>`) with your actual configuration. You can also use `KEY_FILE` and `TOKEN_FILE` to load secrets from protected files (see [issue #1627](https://github.com/henrygd/beszel/issues/1627)).

```ini
[Unit]
Description=Vial Agent Service
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=<path-to-binary>/vial-agent
Environment="LISTEN=45876"
Environment="KEY=<public key>"
Environment="TOKEN=<token>"
Environment="HUB_URL=<hub url>"
# Environment="EXTRA_FILESYSTEMS=sdb"
Restart=on-failure
RestartSec=5
StateDirectory=vial-agent

# Security/sandboxing settings
KeyringMode=private
LockPersonality=yes
NoNewPrivileges=yes
ProtectClock=yes
ProtectHome=read-only
ProtectHostname=yes
ProtectKernelLogs=yes
ProtectSystem=strict
RemoveIPC=yes
RestrictSUIDSGID=true

[Install]
WantedBy=multi-user.target
```

2. Enable and start the service.

```bash
sudo systemctl daemon-reload
sudo systemctl enable vial-agent.service
sudo systemctl start vial-agent.service
```

::::

## macOS and Windows {#windows}

Vial publishes `vial-agent` archives for macOS and Windows on the
[releases page](https://github.com/mleczakm/vial/releases); install them as described in
[Manual download and start](#_2-manual-download-and-start-linux-freebsd-others).
Vial does not publish Homebrew, WinGet or Scoop packages. Those packages install the
**Beszel** agent, which also works with a Vial hub (see [Migrating from Beszel](./what-is-vial#migrating-from-beszel)).

## Home Assistant

See the [Home Assistant Agent page](./third-party-integrations/home-assistant.md) for instructions on setting up the agent as a Home Assistant add-on.

## Synology NAS

The agent can be installed via Docker on Synology NAS systems that support Docker.

For older systems or simpler setups, see the [Synology NAS Agent Package page](./third-party-integrations/synology-package.md) for instructions on setting up the agent as a native Synology package.
