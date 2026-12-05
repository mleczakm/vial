# What Vial adds to Beszel

Vial is a fork of [Beszel](https://github.com/henrygd/beszel). This file lists every change Vial carries on
top of upstream `main`, with the upstream pull request or issue it comes from. Migration from Beszel is 1:1
(see [readme.md](readme.md)).

## Merged upstream pull requests

Each is merged unchanged unless noted; Vial resolved conflicts where a PR no longer applied to current Beszel `main`.

| Upstream | Change | Author |
| --- | --- | --- |
| [henrygd/beszel#2285](https://github.com/henrygd/beszel/pull/2285) | Agent: correct memory stats for a dockerized agent inside an LXC / Proxmox guest; keep Docker CPU/network stats when Docker reports no container memory. Re-applied on top of Beszel's own cgroup memory support (the PR's duplicate cgroup reader was dropped). | @mleczakm |
| [henrygd/beszel#1932](https://github.com/henrygd/beszel/pull/1932) | fix(agent): keep every EXTRA_FILESYSTEMS mount when device keys collide | @BootstrapperSBL |
| [henrygd/beszel#1938](https://github.com/henrygd/beszel/pull/1938) | feat(agent): add BATTERY_DEVICES env var to filter battery devices | @StarsEndX |
| [henrygd/beszel#1946](https://github.com/henrygd/beszel/pull/1946) | fix(hub): case-insensitive email login (#1887) | @BootstrapperSBL |
| [henrygd/beszel#2018](https://github.com/henrygd/beszel/pull/2018) | feat(agent): add per-core CPU frequency chart and base clock (Linux) | @svenvg93 |
| [henrygd/beszel#2113](https://github.com/henrygd/beszel/pull/2113) | fix(agent): preserve extra filesystems with different block devices | @SteffenV |
| [henrygd/beszel#2119](https://github.com/henrygd/beszel/pull/2119) | fix(agent): generic fix for duplicate detection and IO stats for extra filesystems | @SteffenV |
| [henrygd/beszel#2156](https://github.com/henrygd/beszel/pull/2156) | feat(ui): add 6m, 1y, 2y, 5y chart time range filters | @LubosKolouch |
| [henrygd/beszel#2339](https://github.com/henrygd/beszel/pull/2339) | feat(site): sync systems table filter, status, sort and view to URL | @anandghegde |
| [henrygd/beszel#2347](https://github.com/henrygd/beszel/pull/2347) | Use trend-aware SMART health classification for ATA media errors | @VACInc |
| [henrygd/beszel#2423](https://github.com/henrygd/beszel/pull/2423) | fix(hub): keep container colors consistent across Docker charts | @svenvg93 |
| [henrygd/beszel#2436](https://github.com/henrygd/beszel/pull/2436) | feat: add network packets and errors & discards charts | @svenvg93 |
| [henrygd/beszel#2438](https://github.com/henrygd/beszel/pull/2438) | feat(site): add OS column to system table | @svenvg93 |
| [henrygd/beszel#2439](https://github.com/henrygd/beszel/pull/2439) | fix(site): limit chart tooltips to top 10 items | @svenvg93 |
| [henrygd/beszel#2460](https://github.com/henrygd/beszel/pull/2460) | fix(installer): keep systemd agent tokens out of public unit files | @user01010111 |
| [henrygd/beszel#2468](https://github.com/henrygd/beszel/pull/2468) | feat(agent): skip temperatures and fans in LXC and VM guests | @svenvg93 |
| [henrygd/beszel#2496](https://github.com/henrygd/beszel/pull/2496) | feat(agent): monitor LVM volume groups and thin pools | @svenvg93 |
| [henrygd/beszel#2511](https://github.com/henrygd/beszel/pull/2511) | fix(ui): show y axis and unstacked cores in CPU cores chart | @svenvg93 |
| [henrygd/beszel#2596](https://github.com/henrygd/beszel/pull/2596) | fix(agent): handle hotplugged macOS volumes | @nichtlegacy |
| [henrygd/beszel#2607](https://github.com/henrygd/beszel/pull/2607) | fix(site): hide network monitors section when a system has none | @vincentfranstyo |
| [henrygd/beszel#2609](https://github.com/henrygd/beszel/pull/2609) | fix(agent): validate macOS GPU samples and expire stale readings | @tychushu |
| [henrygd/beszel#2612](https://github.com/henrygd/beszel/pull/2612) | fix(site): label binary byte units as KiB/MiB/GiB/TiB | @svenvg93 |
| [henrygd/beszel#2618](https://github.com/henrygd/beszel/pull/2618) | fix(agent): report WinGet upgrade failures and restore stopped service | @JimmyLiuJia |
| [henrygd/beszel#2657](https://github.com/henrygd/beszel/pull/2657) | fix(agent): use matching /extra-filesystems folder for root usage in containers | @bpavlina |
| [henrygd/beszel#2659](https://github.com/henrygd/beszel/pull/2659) | fix(agent): close wedged WebSocket when inbound liveness lapses | @santhiprakash |
| [henrygd/beszel#2671](https://github.com/henrygd/beszel/pull/2671) | feat: add setting for default chart value (average / max 1 min) | @yulman2207 |
| [henrygd/beszel#2678](https://github.com/henrygd/beszel/pull/2678) | fix(install): allow unprivileged ICMP for the agent on OpenWrt | @svenvg93 |
| [henrygd/beszel#2679](https://github.com/henrygd/beszel/pull/2679) | fix(agent): report apt packages deferred by phased rollouts and exclude them from update counts | @Yi-111-a |
| [henrygd/beszel#2695](https://github.com/henrygd/beszel/pull/2695) | feat(site): add historical usage charts to the container sheet | @svenvg93 |
| [henrygd/beszel#2706](https://github.com/henrygd/beszel/pull/2706) | feat(site): add bulk selection toolbar to monitors and alert history | @svenvg93 |
| [henrygd/beszel#2737](https://github.com/henrygd/beszel/pull/2737) | fix(agent): warn when SMART degrades to sysfs-only without smartctl | @santhiprakash |
| [henrygd/beszel#2857](https://github.com/henrygd/beszel/pull/2857) | fix(ui): add PNG favicon fallback for Safari | @aditya-rai-5 |
| [henrygd/beszel#2858](https://github.com/henrygd/beszel/pull/2858) | feat(site): configurable default landing page per user | @x-labb |
| [henrygd/beszel#2891](https://github.com/henrygd/beszel/pull/2891) | fix(agent): never send NaN/Inf stats | @VACInc |
| [henrygd/beszel#2895](https://github.com/henrygd/beszel/pull/2895) | fix(ui): keep container image update indicator visible with long names | @aloneangel45 |
| [henrygd/beszel#2904](https://github.com/henrygd/beszel/pull/2904) | fix(mcp): describe list_alert_events value as the alert threshold | @thejesh23 |
| [henrygd/beszel#2910](https://github.com/henrygd/beszel/pull/2910) | fix(ui) Keep offscreen chart axes stable between displayed samples | @Gabrielhn7 |
| [henrygd/beszel#2911](https://github.com/henrygd/beszel/pull/2911) | feat(monitors): alert after consecutive failed checks | @wendelino |
| [henrygd/beszel#2918](https://github.com/henrygd/beszel/pull/2918) | fix(site): correct chart limits, HTTP targets, alert forms and CSV exports | @hfatih |
| [henrygd/beszel#2920](https://github.com/henrygd/beszel/pull/2920) | fix(site): refresh network monitors after reconnecting | @hfatih |
| [henrygd/beszel#2922](https://github.com/henrygd/beszel/pull/2922) | fix(site): prevent stale system details and clear empty service snapshots | @hfatih |
| [henrygd/beszel#2924](https://github.com/henrygd/beszel/pull/2924) | fix(hub): include GPU package power when averaging records | @ryanchou1994 |
| [henrygd/beszel#2933](https://github.com/henrygd/beszel/pull/2933) | fix(alerts): treat 198.18.0.0/15 as internal for public notifications | @Devehab |
| [henrygd/beszel#2935](https://github.com/henrygd/beszel/pull/2935) | fix(agent): read md raid and emmc capacity in 512-byte sectors | @dhananjay6561 |
| [henrygd/beszel#2936](https://github.com/henrygd/beszel/pull/2936) | fix(agent): show zpool scrub progress while a scan is running | @dhananjay6561 |
| [henrygd/beszel#2938](https://github.com/henrygd/beszel/pull/2938) | fix(hub): restrict non-admin system creation to self-only sharing | @zxcOvosh |
| [henrygd/beszel#2943](https://github.com/henrygd/beszel/pull/2943) | fix(site): preserve HTTP status codes in bulk monitor config | @wiski-i |
| [henrygd/beszel#2945](https://github.com/henrygd/beszel/pull/2945) | fix(agent): handle platform manifest digests in image update checks | @oscar-alvarez-i |
| [henrygd/beszel#2947](https://github.com/henrygd/beszel/pull/2947) | feat(agent): read temperature and fan sensors from the BMC over IPMI … | @cjmielke |
| [henrygd/beszel#2948](https://github.com/henrygd/beszel/pull/2948) | fix(install): report missing agent binary for unsupported architectures | @pcbeingused33 |
| [henrygd/beszel#2958](https://github.com/henrygd/beszel/pull/2958) | fix(alerts): check the IPv4 address behind a NAT64 prefix | @noahkhomer18 |
| [henrygd/beszel#2962](https://github.com/henrygd/beszel/pull/2962) | fix(alerts): use the user's temperature unit in temperature alerts | @Mario-Mohar |
| [henrygd/beszel#2968](https://github.com/henrygd/beszel/pull/2968) | feat(agent): OpenBSD package updates with syspatch and pkg_add | @50bvd |
| [henrygd/beszel#2973](https://github.com/henrygd/beszel/pull/2973) | fix(hub): scope container records to their system | @svenvg93 |
| [henrygd/beszel#2974](https://github.com/henrygd/beszel/pull/2974) | Fix frozen one-minute Proxmox charts after the last guest stops | @pcbeingused33 |
| [henrygd/beszel#1885](https://github.com/henrygd/beszel/pull/1885) | feat(hub): add fixed CPU Y-axis scale setting | @svenvg93 |
| [henrygd/beszel#1886](https://github.com/henrygd/beszel/pull/1886) | feat(agent): collect and display stopped/exited containers | @svenvg93 |
| [henrygd/beszel#2014](https://github.com/henrygd/beszel/pull/2014) | feat(hub): single node mode | @svenvg93 |
| [henrygd/beszel#2429](https://github.com/henrygd/beszel/pull/2429) | feat(agent): send 5 ICMP echoes per network monitor check | @svenvg93 |
| [henrygd/beszel#2664](https://github.com/henrygd/beszel/pull/2664) | feat(monitors): add optional name to network monitors (bulk import: status codes are field 7, name field 8) | @svenvg93 |
| [henrygd/beszel#2855](https://github.com/henrygd/beszel/pull/2855) | feat(site): add optional cores / threads column to systems table | @svenvg93 |
| [henrygd/beszel#2949](https://github.com/henrygd/beszel/pull/2949) | feat(site): make URLs in container and systemd logs clickable (http/https only) | @svenvg93 |
| [henrygd/beszel#2964](https://github.com/henrygd/beszel/pull/2964) | feat: detect OpenBSD as its own operating system | @50bvd |
| [henrygd/beszel#2898](https://github.com/henrygd/beszel/pull/2898), [#2900](https://github.com/henrygd/beszel/pull/2900), [#2955](https://github.com/henrygd/beszel/pull/2955) | Dependency bumps: golang.org/x/net 0.63.0, pocketbase 0.42.3, shoutrrr 0.25.1 (dbx 1.14.0, #2954, is incompatible with pocketbase 0.42.3 and not applied) | dependabot |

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
- No built-in third-party update mirror: Beszel's `gh.beszel.dev` default is removed. `--china-mirrors` / `--mirror`
  need an explicit proxy you trust (`VIAL_MIRROR_HOST` for `vial` / `vial-agent update`), because a mirror serves
  both the archive and its checksum.

## Security review

Every PR merged into Vial is read for security before merging: no new dependencies except from known upstream
modules, no new outbound hosts, no TLS/auth weakening, and a check of `exec`, file-permission, install-script and
HTML-injection changes. A PR that fails this review is not ported.
