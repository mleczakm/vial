# Security Alerts

Vial can look for attacks in container and login logs and notify you when it finds one. To use it, update the hub and the agent, then turn on the **Security** alert for a system. It uses your existing [notifications](./notifications/) and quiet hours.

## What it detects

Counts cover the last 5 to 10 minutes.

| Finding | Triggers on |
| --- | --- |
| SSH brute force | 10 failed logins from one address, or 50 in total |
| **SSH login after failures** | A successful password login from an address and account that just failed at least 5 times |
| sudo / su failures | 5 wrong passwords |
| Web login brute force | 15 rejected login requests from one address, or 100 in total |
| Vulnerability scan | 10 requests for paths like `/.env` or `/.git/` from one address, or 50 in total |
| Injection attempts | 3 requests with SQL injection, path traversal or Log4Shell payloads from one address, or 15 in total |
| **Cryptocurrency miner** | Miner output in a container's logs |
| SYN flood | At least 256 half-open TCP connections in two scans in a row |

Findings in bold suggest a break-in rather than an attempt. They are sent as "Possible break-in".

Vial sends up to eight findings per notification. A finding can trigger another notification after it has been absent for six hours. New findings can trigger notifications while an alert is already active. The alert clears silently about 30 minutes after the activity stops. The hub keeps delivery and retry history in memory. If the hub restarts during an active alert, it repeats critical findings and treats the other findings in the first report as already sent.

## Log sources

- **Container logs** through the Docker or Podman API. Web rules need access logs in the common or combined format (nginx, Apache, Traefik), or JSON from Caddy or Traefik.
- **Host logins** (`sshd`, Dropbear, `sudo`, `su`) from the systemd journal, or an optional authentication log file. Journal access requires the binary agent with [journal access](./systemd.md#journal-access).

For a containerized agent, mount the host log **directory** read-only and set the path to the authentication log. The following example uses `/var/log/auth.log`.

```yaml
volumes:
  - /var/log:/host/log:ro
environment:
  VIAL_AGENT_SECURITY_AUTH_LOG: /host/log/auth.log
```

The agent must have permission to read the file. Mounting the directory lets it find the new file after rename-based log rotation. Mounting just the file can keep the container attached to the old inode. The file source replaces journal scanning when configured. On first opening the file, the agent starts at its end, so existing lines are not replayed. Cursors are in memory and reset on agent restart.

[`EXCLUDE_CONTAINERS`](./environment-variables.md#exclude-containers) also excludes containers from scanning.

## Limitations

- This is not an intrusion detection system. An attacker who leaves nothing in the logs won't be noticed.
- If a service is behind a reverse proxy, its logs may show the proxy's address instead of the client's. Configure the service to log the real address.
- Each scan is limited to 3 seconds, 512 KiB per source and 2 MiB in total. Sources skipped for lack of time or budget are tried first on a later scan. Among equally recent sources, container names containing `caddy`, `traefik`, or `nginx` go first. An incomplete scan is logged and does not clear an active alert.
- The system page shows host-log and container-runtime availability, up to 64 failed or skipped container sources, the freshness of the last scan, and recent Docker cursor recoveries. It appears when a Security alert is enabled for the system. An old agent or a disconnected agent can leave the status unknown or stale.
- The Docker API has no opaque log cursor. Vial resumes from the timestamp and position of the last complete record. If rotation removes the cursor, Vial processes available newer records immediately. After three full-budget reads without progress, Vial skips past the blocked timestamp. If no timestamp can be read, it resumes from the current time. Recovery can skip entries. The system page and agent logs warn about each recovery. Warnings are kept in agent memory for 24 hours, up to 64 sources, and are lost on agent restart. Log lines larger than the per-source budget cannot be scanned.
- For copytruncate rotation, truncation is detected when the current file size falls below the saved offset. A file truncated and regrown beyond that offset between scans cannot be detected reliably. A process that continues writing to a renamed file after it has been drained can also produce missed lines.
- The agent tracks up to 256 ordinary groups and 64 critical groups. Each source and address involved in a suspicious SSH login has its own critical group. The agent tracks failures for up to 4,096 combinations of source, address and account. A scan that runs out of group or account capacity is marked incomplete.
- Failed notification delivery is retried with a delay that grows from one to 15 minutes while the finding remains active. A partial failure can cause duplicate notifications on channels that already succeeded.
- Vial only notifies. It doesn't block addresses.

## Agent load

The agent doesn't scan anything unless the alert is enabled. When it is, the agent makes one short pass a minute over new lines, one source at a time. It keeps the optional authentication file open between scans to drain it across rotation.

## Privacy

The agent analyzes logs locally. It sends finding types, container names, counts and relevant addresses to the hub. It also reports scan times, source availability and cursor recovery warnings. The system page exposes this status to users with access to the system. The status endpoint excludes finding details and IP addresses. Raw log lines and account names stay on the agent.

To make sure an agent never scans logs, whatever is enabled on the hub, set `SKIP_SECURITY_SCAN=true` on the agent.
