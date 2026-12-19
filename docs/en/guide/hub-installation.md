# Hub Installation

Vial supports installation via Docker/ Podman or single binary file.

::: tip
Check the [Getting Started](./getting-started.md) guide if you're setting up Vial for the first time.
:::

## Docker or Podman

All methods will start the Vial service on port `8090` and mount the `./vial_data` directory for persistent storage.

::: code-group

```yaml [docker-compose.yml]
services:
  vial:
    image: ghcr.io/mleczakm/vial
    container_name: vial
    restart: unless-stopped
    environment:
      - APP_URL=http://localhost:8090
    ports:
      - 8090:8090
    volumes:
      - ./vial_data:/vial_data
```

```bash [docker run]
docker volume create vial_data && \
docker run -d \
  --name vial \
  --restart=unless-stopped \
  --volume vial_data:/vial_data \
  -e APP_URL=http://localhost:8090 \
  -p 8090:8090 \
  ghcr.io/mleczakm/vial
```

```bash [podman run]
podman volume create vial_data && \
podman run -d \
  --name vial \
  --restart=unless-stopped \
  --volume vial_data:/vial_data \
  -e APP_URL=http://localhost:8090 \
  -p 8090:8090 \
  docker.io/henrygd/vial
```

:::

<!--@include: ./parts/hub-docker-instructions.md-->

## Binary

Vial is written in pure Go and can be easily compiled (or cross-compiled) if a prebuilt binary isn't available.

### 1. Linux / FreeBSD install script

This command downloads and runs our `install-hub.sh` script. The script installs the latest binary and creates a systemd service on Linux or an rc.d service on FreeBSD. FreeBSD builds support amd64 and arm64.

- `-u` : Uninstall
- `-p <port>` : Specify a port number (default: 8090)
- `-c <url>` : Use a custom GitHub mirror URL (e.g. https://ghfast.top/ )
- `--auto-update`: Enable automatic daily updates
- `-h`: Show help

```bash
curl -sL https://raw.githubusercontent.com/mleczakm/vial/main/supplemental/scripts/install-hub.sh -o /tmp/install-hub.sh && chmod +x /tmp/install-hub.sh && /tmp/install-hub.sh
```

### 2. Manual download and start (Linux, FreeBSD, others)

On OpenBSD, download `vial_openbsd_amd64.tar.gz` or `vial_openbsd_arm64.tar.gz` and start the hub manually. The install script does not configure OpenBSD services.

::: details Click to expand/collapse

#### Download

Download the latest binary from [releases](https://github.com/mleczakm/vial/releases) that matches your server's CPU architecture and run it manually. You will need to create a service manually to keep it running after reboot.

```bash
curl -sL "https://github.com/mleczakm/vial/releases/latest/download/vial_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m | sed -e 's/x86_64/amd64/' -e 's/armv6l/arm/' -e 's/armv7l/arm/' -e 's/aarch64/arm64/').tar.gz" | tar -xz -O vial | tee ./vial >/dev/null && chmod +x vial
```

#### Start the hub

```bash
./vial serve --http "0.0.0.0:8090"
```

#### Update the hub

```bash
./vial update
```

#### Create a service (optional)

If your system uses systemd, you can create a service to keep the hub running after reboot.

1. Create a service file in `/etc/systemd/system/vial.service`, replacing `{/path/to/working/directory}` with the path to the working directory. A non-root user can be used if the user has write access to the working directory.

```ini
[Unit]
Description=Vial Hub
After=network.target

[Service]
Type=simple
Restart=always
RestartSec=3
User=root
WorkingDirectory={/path/to/working/directory}
ExecStart={/path/to/working/directory}/vial serve --http "0.0.0.0:8090"

[Install]
WantedBy=multi-user.target
```

2. Enable and start the service.

```bash
sudo systemctl daemon-reload
sudo systemctl enable vial.service
sudo systemctl start vial.service
```

:::

### 3. Manual compile and start (any platform)

::: details Click to expand/collapse

#### Compile

See [Compiling](./compiling.md) for information on how to compile the hub yourself.

#### Start the hub

```bash
./vial serve --http "0.0.0.0:8090"
```

#### Update the hub

```bash
./vial update
```

#### Create a service (optional)

If your system uses systemd, you can create a service to keep the hub running after reboot.

1. Create a service file in `/etc/systemd/system/vial.service`. A non-root user can be used if the user has write access to the working directory.

```ini
[Unit]
Description=Vial Hub
After=network.target

[Service]
Type=simple
Restart=always
RestartSec=5
User=root
WorkingDirectory={/path/to/working/directory}
ExecStart={/path/to/working/directory}/vial serve --http "0.0.0.0:8090"

[Install]
WantedBy=multi-user.target
```

2. Enable and start the service.

```bash
sudo systemctl daemon-reload
sudo systemctl enable vial.service
sudo systemctl start vial.service
```

:::

## Backing up the hub

There are two methods you can use to back up the hub:

1. Use the backup feature located in the hub at `/#/settings/backups`, which can save to disk or to S3-compatible storage and restore from either.

2. Stop the hub and copy the whole `vial_data` directory.
