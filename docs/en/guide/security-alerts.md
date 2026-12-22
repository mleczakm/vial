---
description: Enable Security Alerts in Vial, connect host and container logs, and check whether your agent can read each source.
---

# Security Alerts

Vial can notify you when someone repeatedly tries to sign in, probes sensitive web paths or appears to have gained access to a system. The agent analyzes logs locally. Alerts use your existing notification channels and quiet hours.

## Enable the alert

1. Update the Vial hub and the agent on the system to **0.23.0 or later**.
2. In [Settings → Notifications](./notifications/), configure email or a notification URL. For a URL, use **Test URL** to check delivery.
3. In **All Systems**, select the **Alerts** bell in the system's row and turn on **Security**.
4. Open the system page and check **Security log sources**. Allow two polling cycles for the first report. The first request starts a background scan and a later request returns the results.

Scanning is off by default. On a shared system, the agent scans while at least one user has the alert enabled. Turning off your own alert stops your notifications. To disable scanning for everyone on that agent, set `VIAL_AGENT_SKIP_SECURITY_SCAN=true` and restart the agent.

## Choose log sources

### Host authentication

The **binary agent** can read SSH, Dropbear, sudo and su events from the systemd journal. Follow the [journal access instructions](./systemd.md#journal-access) and restart the agent after changing permissions. Disabling systemd monitoring or systemd logs also disables this source.

The **Docker agent** needs a readable host authentication file for host login events. The official images do not include `journalctl`. If your host writes `/var/log/auth.log`, merge the following settings into your existing Compose service, keeping its other mounts and environment variables.

```yaml
services:
  vial-agent:
    volumes:
      - /var/log:/host/log:ro
    environment:
      VIAL_AGENT_SECURITY_AUTH_LOG: /host/log/auth.log
```

Recreate the agent container. Check that **Host authentication logs** shows **Available**. If your host writes to `/var/log/secure`, use `/host/log/secure` instead. On a journal-only host, use the binary agent or configure the host to write an authentication log.

::: tip Limit access to host logs
The example makes the host log directory readable inside the agent container. If possible, write authentication events to a dedicated directory and mount only that directory read-only. Mounting the directory lets the agent find a replacement file after rotation. A single-file mount can stay attached to the old file.
:::

Both agent types support `VIAL_AGENT_SECURITY_AUTH_LOG`. Use the path as seen by the agent. Setting it replaces journal scanning, even if the file is unreadable. On first opening the file, the agent starts at the end and processes new complete lines.

### Container logs

The agent reads logs from running containers through the Docker or Podman API. It skips containers matched by [`EXCLUDE_CONTAINERS`](./environment-variables.md#exclude-containers). The hub's `CONTAINER_DETAILS` setting controls viewing logs in the web interface. Use the agent settings to control scanning.

For web alerts, send access logs to the container's standard output or standard error. Vial recognizes common and combined access logs from servers such as nginx and Apache, and JSON access logs from Caddy and Traefik. If the application writes only to a file inside the container, those requests are invisible to the container log reader.

Behind a reverse proxy, check that access logs contain the real client address. If every request appears to come from the proxy, separate clients can count toward the same limit.

## Check scan coverage

**Security log sources** shows the last scan received by the hub, the host authentication source and the container runtime. A successful read confirms that Vial could access a source. It cannot confirm that a particular service is writing compatible logs.

| What you see | What to check |
| --- | --- |
| Waiting for the first security scan | Check the agent version, its connection and `VIAL_AGENT_SKIP_SECURITY_SCAN`. |
| Scan status is not current | The system is offline or the hub lacks a recent, timestamped scan. Check the agent connection and logs. A repeated cached report does not refresh the timestamp. |
| Host authentication logs unavailable | Check journal access or configure an authentication file. The agent can still scan containers. |
| Container runtime not configured | Check the agent's runtime connection if you expect container coverage. Host authentication monitoring can work independently. |
| Incomplete scan | Check the listed containers, file permissions and agent logs. A source may have failed or exceeded its time or byte limit. An incomplete report cannot clear an active alert. |
| Cursor no longer available | Rotation may have removed the last Docker record. The agent reads available newer records immediately. Review retained logs around the indicated time. |
| Cursor could not advance | Repeated reads hit the size limit at the same position. The agent skipped ahead to resume scanning. Check for oversized lines or many records sharing a timestamp. |

The panel lists up to 64 failed or skipped containers. Cursor warnings remain visible for 24 hours, up to 64 sources, even after a later scan succeeds. Restarting the agent clears these warnings and its read positions. The [status API](./rest-api.md#security-scan-status) exposes the same coverage information.

## What triggers a notification

Counts are tracked separately for each source over approximately 5 to 10 minutes. The SYN flood rule uses TCP connection counts from the agent.

| Finding | Trigger |
| --- | --- |
| SSH brute force | 10 failed logins from one address, or 50 in total |
| **SSH login after failures** | A password login succeeds after at least 5 failures for the same account and address |
| sudo or su failures | 5 wrong passwords |
| Web login brute force | 15 rejected login requests from one address, or 100 in total |
| Vulnerability scan | 10 requests for sensitive paths such as `/.env` or `/.git/` from one address, or 50 in total |
| Injection attempts | 3 suspicious requests from one address, or 15 in total |
| **Cryptocurrency miner** | Miner output appears in a container's logs |
| Possible SYN flood | At least 256 half-open TCP connections in two consecutive scans |

**Possible break-in** notifications cover the two findings in bold. Check whether the sign-in or mining workload was expected. Other alerts use **Suspicious activity**. Vial sends notifications only. It does not block addresses or stop containers.

For example, five failed password attempts for `alice` followed by a successful password login for `bob` from the same IP do not trigger a possible break-in. A successful login for `alice` from that address does. A later suspicious login from another address can trigger a separate notification while the first alert is active.

## Delivery and recovery

- Each notification contains up to eight findings. New findings can trigger another message while an alert is active. A previously reported finding becomes eligible again after six hours without that finding.
- If delivery fails, the hub retries while the finding remains active. The delay starts at one minute and grows to 15 minutes. A partial failure can cause duplicates on channels that already succeeded.
- An alert clears silently about 30 minutes after its rules stop matching. Clearing an alert does not confirm that a system is safe.
- The hub keeps delivery history in memory. After a restart during an active alert, the hub repeats critical findings and treats other findings in the first report as already sent.

## Scan limits and privacy

The agent runs one background pass about once a minute, reading one source at a time. Each pass has a three-second time limit, a 512 KiB limit per source and a 2 MiB total limit. Host authentication is checked first. Containers skipped because of the limits get priority on a later pass. Among equally recent sources, names containing `caddy`, `traefik` or `nginx` go first.

Docker has no stable record cursor. The agent resumes at the last timestamp and skips the entries already read at that timestamp. After three full-budget reads without progress, it skips past the blocked timestamp. If it cannot read a timestamp, it resumes from the current time. This can miss entries. Lines larger than the per-source budget cannot be scanned.

For file rotation, the agent drains a renamed file before opening its replacement. It can miss late writes to the old file. With copytruncate, it detects truncation only if the file is still shorter than the saved offset at the next scan.

The agent tracks up to 256 ordinary groups, 64 critical groups and 4,096 combinations of source, address and SSH account. Suspicious SSH logins have separate critical groups per source and address. Exhausting group or account capacity marks the scan incomplete.

Security Alerts sends finding types, container names, counts, relevant IP addresses, scan times and source status to the hub. Raw log lines and account names stay on the agent. Users with access to the system can see coverage information. The status panel and its API omit findings and their IP addresses.
