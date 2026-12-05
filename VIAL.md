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

- `update` command and hub "new version" check use [mleczakm/vial releases](https://github.com/mleczakm/vial/releases).
- Install scripts and example compose files point at Vial releases and `ghcr.io/mleczakm/vial/*` images.
