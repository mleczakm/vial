# Security Alerts

Vial can look for attacks in container and login logs and notify you when it finds one. To use it, update the hub and the agent, then turn on the **Security** alert for a system. It uses your existing [notifications](./notifications/) and quiet hours.

## What it detects

Counts cover the last 5 to 10 minutes.

| Finding | Triggers on |
| --- | --- |
| SSH brute force | 10 failed logins from one address, or 50 in total |
| **SSH login after failures** | A successful password login from an address that just failed at least 5 times |
| sudo / su failures | 5 wrong passwords |
| Web login brute force | 15 rejected login requests from one address, or 100 in total |
| Vulnerability scan | 10 requests for paths like `/.env` or `/.git/` from one address, or 50 in total |
| Injection attempts | 3 requests with SQL injection, path traversal or Log4Shell payloads from one address, or 15 in total |
| **Cryptocurrency miner** | Miner output in a container's logs |
| SYN flood | At least 256 half-open TCP connections in two scans in a row |

Findings in bold suggest a break-in rather than an attempt. They are sent as "Possible break-in".

You get one notification per finding, and another only after it has been gone for 6 hours. New findings are always sent, even if the alert is already active. The alert clears without a notification about 30 minutes after the activity stops.

## Log sources

- **Container logs** through the Docker or Podman API. Web rules need access logs in the common or combined format (nginx, Apache, Traefik), or JSON from Caddy or Traefik.
- **Host logins** (`sshd`, Dropbear, `sudo`, `su`) from the systemd journal. This needs the binary agent with [journal access](./systemd.md#journal-access). **An agent running in Docker can't see host logins.**

[`EXCLUDE_CONTAINERS`](./environment-variables.md#exclude-containers) also excludes containers from scanning.

## Limitations

- This is not an intrusion detection system. An attacker who leaves nothing in the logs won't be noticed.
- If a service is behind a reverse proxy, its logs may show the proxy's address instead of the client's. Configure the service to log the real address.
- At most the newest 2,000 lines or 1 MB are read per source each minute.
- Vial only notifies. It doesn't block addresses.

## Agent load

The agent doesn't scan anything unless the alert is enabled. When it is, the agent makes one short pass a minute over new lines, one source at a time. It keeps no log streams open between scans.

## Privacy

Logs are analyzed on the agent. Only the type of finding, the container name, a count and up to three addresses are sent to the hub.

To make sure an agent never scans logs, whatever is enabled on the hub, set `SKIP_SECURITY_SCAN=true` on the agent.
