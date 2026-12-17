:::: details Click to view complete `docker-compose.yml` config including local agent

::: tip IMPORTANT

This configuration should work out of the box, but you must follow these steps when adding the system in the web UI:

1. Update the `KEY` and `TOKEN` environment variables with your public key and token, then restart the agent:

```
docker compose up -d
```

2. Use the unix socket path as the **Host / IP** in the web UI:

```
/vial_socket/vial.sock
```

:::

::: code-group

```yaml [docker-compose.yml]
services:
  vial:
    image: ghcr.io/mleczakm/vial:latest
    container_name: vial
    restart: unless-stopped
    environment:
      APP_URL: http://localhost:8090
    ports:
      - 8090:8090
    volumes:
      - ./vial_data:/vial_data
      - ./vial_socket:/vial_socket
    # The image has a built-in healthcheck (checks /api/health on port 8090 every 60s).
    # If you change the port, override it - see the Healthchecks guide:
    # https://mleczakm.github.io/vial/guide/healthchecks

  vial-agent:
    image: ghcr.io/mleczakm/vial-agent:latest
    container_name: vial-agent
    restart: unless-stopped
    network_mode: host
    volumes:
      - ./vial_agent_data:/var/lib/vial-agent
      - ./vial_socket:/vial_socket
      - /var/run/docker.sock:/var/run/docker.sock:ro
    environment:
      LISTEN: /vial_socket/vial.sock
      HUB_URL: http://localhost:8090
      TOKEN: <token>
      KEY: "<key>"
    # The image has a built-in healthcheck (every 60s) - see the Healthchecks guide:
    # https://mleczakm.github.io/vial/guide/healthchecks
```

::::

:::: details Click to view instructions for running `docker compose`

::: tip NOTE
If you prefer to set up containers in a different way, please feel free to do so.
:::

1. Install [Docker](https://docs.docker.com/engine/install/) and [Docker Compose](https://docs.docker.com/compose/install/) if you haven't already.

2. Copy the `docker-compose.yml` content.

3. Create a directory somewhere to store the `docker-compose.yml` file.

```bash
mkdir vial
cd vial
```

4. Create a `docker-compose.yml` file, paste in the content, and save it.

::: code-group

```bash [nano]
nano docker-compose.yml
```

```bash [vim]
vim docker-compose.yml
```

```bash [emacs]
emacs docker-compose.yml
```

```bash [vscode]
code docker-compose.yml
```

:::

5. Change the `APP_URL` environment variable to the URL you’ll use to access the Hub (for example, a domain name or public IP including port if needed)

6. Start the service.

```bash
docker compose up -d
```

::::
