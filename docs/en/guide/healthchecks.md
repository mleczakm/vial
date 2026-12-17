# Healthchecks

The `vial` (hub) and `vial-agent` Docker images ship with a built-in healthcheck, so `docker ps` shows `(healthy)` out of the box. You don't need to add anything to your compose file.

Both checks are deliberately light. They run once a minute, and each is a short-lived process that does a single cheap operation:

| Image | Command | What it does |
| --- | --- | --- |
| Hub | `/vial health` | One `GET /api/health` request to `127.0.0.1:8090`. It doesn't open the database or start the hub. |
| Agent | `/agent health` | Reads the modification time of a file in `/dev/shm`. No network, no Docker socket access, no shell. |

During the first seconds after a start, Docker checks every 5 seconds (`start-interval`, Docker 25+) so the container turns healthy quickly. After that it checks every 60 seconds, and a container turns `unhealthy` after 3 failed checks in a row.

::: tip
Vial also reads the health of the containers it monitors. A failing healthcheck on the Vial hub or agent container shows up in the Containers table and can trigger container alerts like any other container.
:::

## What each check means

**Hub:** `/api/health` returned a `200` status code.

**Agent:** the agent process is running and its main loop is alive. It refreshes the health file every 90 seconds, and the check fails if the file is older than 90 seconds. This does not mean the agent is connected to the hub.

## Change the interval

Set `healthcheck` in your compose file to override the one in the image. Only the fields you set change.

```yaml
services:
  vial-agent:
    healthcheck:
      test: ['CMD', '/agent', 'health']
      interval: 120s
```

The checks add a bit of CPU overhead on each run. We recommend an interval of `60s` or more.

## Hub on a different port

The built-in hub check uses port `8090`. If you change the port with `--http`, point the check at the new one. The URL is relative to the container, not the host.

```yaml
services:
  vial:
    command: ['serve', '--http=0.0.0.0:9000']
    healthcheck:
      test: ['CMD', '/vial', 'health', '--url', 'http://127.0.0.1:9000']
```

Mapping a different host port (for example `9000:8090`) doesn't need any change.

::: warning
Keep the check in exec form (`['CMD', ...]` in compose). The hub and default agent images have no shell, so a shell-form check such as `docker run --health-cmd '/vial health'` or `test: CMD-SHELL ...` fails with `/bin/sh: no such file`.
:::

## Turn the healthcheck off

```yaml
services:
  vial:
    healthcheck:
      disable: true
```

Or with `docker run`, use `--no-healthcheck`.
