# What Vial adds to Beszel

Vial is a fork of [Beszel](https://github.com/henrygd/beszel). This file lists every change Vial carries on
top of upstream `main`, with the upstream pull request or issue it comes from. Migration from Beszel is 1:1
(see [readme.md](readme.md)).

## Merged upstream pull requests

| Upstream | Change |
| --- | --- |
| [henrygd/beszel#2285](https://github.com/henrygd/beszel/pull/2285) | Agent: correct memory stats for a dockerized agent inside an LXC / Proxmox guest; keep Docker CPU/network stats when Docker reports no container memory. |

## Fixed upstream issues

| Upstream | Change |
| --- | --- |

## Fork-only changes

- Named Vial: binaries `vial` / `vial-agent`, images `ghcr.io/mleczakm/vial` / `ghcr.io/mleczakm/vial-agent`
  (`-nvidia`, `-intel`, `:alpine`, `:slim` variants), new logo and favicon, UI and notification texts.
- 1:1 migration from Beszel: an existing `beszel_data` / `/var/lib/beszel-agent` / `~/.config/beszel` is
  reused; `VIAL_*` env vars are read before `BESZEL_*`; agent `update` restarts `vial-agent` or `beszel-agent` services.
- Agents send `X-Vial` on WebSocket connect; the hub accepts `X-Vial` and Beszel's `X-Beszel`.
- `update` commands and the hub's "new version" check use [mleczakm/vial releases](https://github.com/mleczakm/vial/releases).
- Install scripts and Add System snippets install Vial; Homebrew, Scoop, WinGet and Debian packages are not published.
- Footer links to Beszel and to [suppi.pl/mleczakm](https://suppi.pl/mleczakm).
