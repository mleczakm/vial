# What Vial adds to Beszel

Vial is a fork of [Beszel](https://github.com/henrygd/beszel). This file lists every change Vial carries on
top of upstream `main`, with links to the relevant pull requests, issues, and commits. Migration from Beszel is 1:1
(see [readme.md](readme.md)).

## Merged upstream pull requests

Vial ports these changes from Beszel pull requests, with adaptations where needed for the fork.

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

| [henrygd/beszel#1905](https://github.com/henrygd/beszel/pull/1905) | feat: add last-updated timestamp column to dashboard | @vincent067 |
| [henrygd/beszel#2010](https://github.com/henrygd/beszel/pull/2010) | feat(hub): show separate upload/download speeds in system table net column (wire keys 103/104) | @svenvg93 |
| [henrygd/beszel#2029](https://github.com/henrygd/beszel/pull/2029) | feat(hub: add alert for system reboots (wire key 109) | @svenvg93 |
| [henrygd/beszel#2111](https://github.com/henrygd/beszel/pull/2111) | Show GPU VRAM usage on dashboard overview (wire keys 100/101) | @mha-py |
| [henrygd/beszel#2140](https://github.com/henrygd/beszel/pull/2140) | feat: add swap usage to dashboard fields (wire keys 105/106) | @alyldas |
| [henrygd/beszel#2167](https://github.com/henrygd/beszel/pull/2167) | feat(ui): persist theme preference in user settings | @milanobrtlik |
| [henrygd/beszel#2169](https://github.com/henrygd/beszel/pull/2169) | fix(hub): recover from panics in detached background goroutines | @milanobrtlik |
| [henrygd/beszel#2546](https://github.com/henrygd/beszel/pull/2546) | fix(alerts): resolve stuck status alerts on next update; add option to keep resolved alerts until dismissed | @VACInc |
| [henrygd/beszel#2601](https://github.com/henrygd/beszel/pull/2601) | fix(hub): show update counts for offline systems | @JimmyLiuJia |
| [henrygd/beszel#2696](https://github.com/henrygd/beszel/pull/2696) | feat: detect when a system reboot is required (wire key 106) | @svenvg93 |
| [henrygd/beszel#2698](https://github.com/henrygd/beszel/pull/2698) | feat(alerts): add package updates alerts and localize the duration selector | @gzju |
| [henrygd/beszel#2723](https://github.com/henrygd/beszel/pull/2723) | feat(site): show network monitor uptime percentage for 24h and 30d | @NiWe03 |
| [henrygd/beszel#2796](https://github.com/henrygd/beszel/pull/2796) | feat(agent): add TCP connection stats by state and interface (wire keys 107/108) | @svenvg93 |
| [henrygd/beszel#2814](https://github.com/henrygd/beszel/pull/2814) | feat(charts): retain one-minute maxima across metric charts | @VACInc |
| [henrygd/beszel#2942](https://github.com/henrygd/beszel/pull/2942) | fix(ui): avoid layout shift when GPU and container tabs load | @svenvg93 |
| [henrygd/beszel#2977](https://github.com/henrygd/beszel/pull/2977) | Include all reported sensors, including GPUs, in temperature alerts. | @ruanchaves |
| [henrygd/beszel#2980](https://github.com/henrygd/beszel/pull/2980) | Fall back to the root UI path when `APP_URL` is malformed. | @rasty94 |
| [henrygd/beszel#2981](https://github.com/henrygd/beszel/pull/2981) | Preserve TLS when the agent's hub URL starts with `wss://`. | @rasty94 |
| [henrygd/beszel#2982](https://github.com/henrygd/beszel/pull/2982) | Ignore extra filesystems that report zero capacity when evaluating disk alerts. | @rasty94 |
| [henrygd/beszel#2983](https://github.com/henrygd/beszel/pull/2983) | Verify remote Proxmox HTTPS certificates by default. In Vial, only an explicit `PROXMOX_INSECURE_TLS=true` disables verification for those endpoints. | @rasty94 |
| [henrygd/beszel#2986](https://github.com/henrygd/beszel/pull/2986) | Show the last recorded Btrfs scrub result and error count in Storage Pools. | @zrajesh |
| [henrygd/beszel#2987](https://github.com/henrygd/beszel/pull/2987) | Update the MCP Go SDK to 1.9.0. | dependabot |
| [henrygd/beszel#2995](https://github.com/henrygd/beszel/pull/2995) | Select the 32-bit ARM hub archive on `armv6l` and `armv8l`. | @pcbeingused33 |
| [henrygd/beszel#2996](https://github.com/henrygd/beszel/pull/2996) | Keep live container charts advancing when containers stop reporting. | @pcbeingused33 |
| [henrygd/beszel#3001](https://github.com/henrygd/beszel/pull/3001) | Accept padded ICMP echo replies while checking the full request token in Vial's five-ping probes. | @TejasLamba2006 |
| [henrygd/beszel#3005](https://github.com/henrygd/beszel/pull/3005) | Average each temperature and fan sensor over the samples that include it. | @farisbasha |
| [henrygd/beszel#3008](https://github.com/henrygd/beszel/pull/3008) | Keep polling AMD GPUs after intermittent rocm-smi failures. | @gadgilrajeev |
| [henrygd/beszel#3009](https://github.com/henrygd/beszel/pull/3009) | Clear per-interface byte rates when a bandwidth sample is rejected. Preserve cumulative byte counters. | @gadgilrajeev |
| [henrygd/beszel#3010](https://github.com/henrygd/beszel/pull/3010) | Filter stale containers using the newest report from each container’s own system. | @svenvg93 |
| [henrygd/beszel#2000](https://github.com/henrygd/beszel/pull/2000) | Base the existing Last Seen column on the last report stored by the hub, including for paused systems. | @svenvg93 |
| [henrygd/beszel#2125](https://github.com/henrygd/beszel/pull/2125) | Add an optional Containers column with a count of unhealthy or crashed containers. Keep Vial's numeric container count for existing clients. | @jk779 |
| [henrygd/beszel#3014](https://github.com/henrygd/beszel/pull/3014) | Keep reporting DNF package updates from readable repositories when some cannot be loaded. | @zxcOvosh |
| [henrygd/beszel#3017](https://github.com/henrygd/beszel/pull/3017) | Keep collecting macOS battery data when the plist contains invalid XML characters. | @santhiprakash |
| [henrygd/beszel#3021](https://github.com/henrygd/beszel/pull/3021) | Show isolated samples in area charts as well as line charts. | @svenvg93 |
| [henrygd/beszel#3023](https://github.com/henrygd/beszel/pull/3023) | Keep every battery reading when names collide with generated suffixes. | @Manoj7ar |
| [henrygd/beszel#3027](https://github.com/henrygd/beszel/pull/3027) | Omit Docker log excerpts from health alerts when `CONTAINER_DETAILS=false`. | @rasty94 |
| [henrygd/beszel#3031](https://github.com/henrygd/beszel/pull/3031) | Expose container states and phased package updates through MCP. | @svenvg93 |
| [henrygd/beszel#3035](https://github.com/henrygd/beszel/pull/3035) | Return safe heartbeat errors, including when a redirect fails. | @ngoc-quoc-huynh |
| [henrygd/beszel#3036](https://github.com/henrygd/beszel/pull/3036) | Retry failed ZFS fetches after a WebSocket reconnect. | @krapplehu |
| [henrygd/beszel#3037](https://github.com/henrygd/beszel/pull/3037) | Close realtime subscriptions that finish opening after the component unmounts. | @rasty94 |
| [henrygd/beszel#3042](https://github.com/henrygd/beszel/pull/3042) | Scale line and area charts using samples in the visible time range. | @hfatih |
| [henrygd/beszel#3055](https://github.com/henrygd/beszel/pull/3055) | Prefer hybrid post-quantum SSH key exchange and keep Curve25519 available for older peers. | @pqshift |
| [henrygd/beszel#3060](https://github.com/henrygd/beszel/pull/3060) | Enforce Docker container exclusions in agent log and inspect requests, alongside Vial's existing hub-side container scope. | @lumpenop |
| [Upstream commit acef4e3d](https://github.com/henrygd/beszel/commit/acef4e3da996a5b599c302e1d5686f8b08c874e5) | Enforce the configured default role when registering an OAuth user. | @henrygd |
| [henrygd/beszel#2613](https://github.com/henrygd/beszel/pull/2613) | Build the hub for FreeBSD arm64 and OpenBSD amd64 and arm64. Allow FreeBSD arm64 in Vial's installer and direct OpenBSD users to manual downloads. | @svenvg93 |
| [henrygd/beszel#2965](https://github.com/henrygd/beszel/pull/2965) | Read decimal SCSI SMART counters in whole GB. Validate fractional digits and keep integer precision. | @adityajai119 |
| [henrygd/beszel#3068](https://github.com/henrygd/beszel/pull/3068) | Cap Linux fan readings at 65,535 RPM to prevent overflow. | @svenvg93 |
| [henrygd/beszel#3069](https://github.com/henrygd/beszel/pull/3069) | Rescale container and Proxmox guest charts to match Vial's text filters. | @svenvg93 |
| [henrygd/beszel#3071](https://github.com/henrygd/beszel/pull/3071) | Keep chart colors more stable by giving long-running containers first choice of colors based on their names. | @svenvg93 |
| [Upstream commit ee4df81e](https://github.com/henrygd/beszel/commit/ee4df81ec57a07d08867dcab594cb4e32d18999d) | Send realtime updates while the hub is still loading systems after a restart. | @henrygd |

## Fixed upstream issues

Issues in the Beszel tracker addressed by the ports above.

| Upstream | Issue | Solved by |
| --- | --- | --- |
| [henrygd/beszel#366](https://github.com/henrygd/beszel/issues/366) | [Feature]: Keep color for docker container across graphs | [#2423](https://github.com/henrygd/beszel/pull/2423) |
| [henrygd/beszel#437](https://github.com/henrygd/beszel/issues/437) | [Feature request] System reboot notification | [#2029](https://github.com/henrygd/beszel/pull/2029) |
| [henrygd/beszel#512](https://github.com/henrygd/beszel/issues/512) | [Feature] Detect when a system reboot is required | [#2696](https://github.com/henrygd/beszel/pull/2696) |
| [henrygd/beszel#656](https://github.com/henrygd/beszel/issues/656) | [Feature]: Monitor LVM size | [#2496](https://github.com/henrygd/beszel/pull/2496) |
| [henrygd/beszel#899](https://github.com/henrygd/beszel/issues/899) | [Feature]: CPU core clock | [#2018](https://github.com/henrygd/beszel/pull/2018) |
| [henrygd/beszel#1084](https://github.com/henrygd/beszel/issues/1084) | [Feature]: Enhance Tooltip when having a lot of data [Docker and Temperature] | [#2439](https://github.com/henrygd/beszel/pull/2439) |
| [henrygd/beszel#1379](https://github.com/henrygd/beszel/issues/1379) | [Feature]: Single node dashboard mode | [#2014](https://github.com/henrygd/beszel/pull/2014) |
| [henrygd/beszel#1381](https://github.com/henrygd/beszel/issues/1381) | [Feature]:  Separate upload and download bandwidth on System Table | [#2010](https://github.com/henrygd/beszel/pull/2010) |
| [henrygd/beszel#1529](https://github.com/henrygd/beszel/issues/1529) | [Feature]: Display OS Type (Icons/name) and IP Addresses on the Main Dashboard | [#2438](https://github.com/henrygd/beszel/pull/2438) |
| [henrygd/beszel#1776](https://github.com/henrygd/beszel/issues/1776) | [Feature]: Temperature alerts do not use configured Unit preferences | [#2962](https://github.com/henrygd/beszel/pull/2962) |
| [henrygd/beszel#1782](https://github.com/henrygd/beszel/issues/1782) | [Bug]: Root disk reports container overlay (10MB) instead of host filesystem when running on ZFS (TrueNAS) | [#2657](https://github.com/henrygd/beszel/pull/2657) |
| [henrygd/beszel#1786](https://github.com/henrygd/beszel/issues/1786) | [Feature]: Collect and display stopped/exited/crashed containers | [#1886](https://github.com/henrygd/beszel/pull/1886) |
| [henrygd/beszel#1814](https://github.com/henrygd/beszel/issues/1814) | Feature Request: Option to lock Y-Axis scaling to 0-100% | [#1885](https://github.com/henrygd/beszel/pull/1885) |
| [henrygd/beszel#1887](https://github.com/henrygd/beszel/issues/1887) | [Bug]: Login E-Mail is case Sensitive | [#1946](https://github.com/henrygd/beszel/pull/1946) |
| [henrygd/beszel#1931](https://github.com/henrygd/beszel/issues/1931) | [Bug]: Binary agent only detects one EXTRA_FILESYSTEMS mount when multiple systemd automount filesystems are configured | [#1932](https://github.com/henrygd/beszel/pull/1932) |
| [henrygd/beszel#1937](https://github.com/henrygd/beszel/issues/1937) | [Feature]: Add option to filter/select specific batteries | [#1938](https://github.com/henrygd/beszel/pull/1938) |
| [henrygd/beszel#2073](https://github.com/henrygd/beszel/issues/2073) | [Bug]: Intel iGPU Power draw inconsistent | [#2924](https://github.com/henrygd/beszel/pull/2924) |
| [henrygd/beszel#2100](https://github.com/henrygd/beszel/issues/2100) | [Feature]: Disable temperature metrics on Virtual Hosts | [#2468](https://github.com/henrygd/beszel/pull/2468) |
| [henrygd/beszel#2103](https://github.com/henrygd/beszel/issues/2103) | [Bug]: Extra filesystem is ignored as duplicate when Docker Root Dir is located on the same partition | [#2113](https://github.com/henrygd/beszel/pull/2113) |
| [henrygd/beszel#2139](https://github.com/henrygd/beszel/issues/2139) | [Feature]: Add swap usage to dashboard visible fields | [#2140](https://github.com/henrygd/beszel/pull/2140) |
| [henrygd/beszel#2154](https://github.com/henrygd/beszel/issues/2154) | [Bug]: Hub crashes with nil pointer dereference in SMART handling (upsertSmartDeviceRecord) | [#2169](https://github.com/henrygd/beszel/pull/2169) |
| [henrygd/beszel#2162](https://github.com/henrygd/beszel/issues/2162) | [Bug]: Windows agent doesn't report status when laptop is in hibernation then woken again. | [#2659](https://github.com/henrygd/beszel/pull/2659) |
| [henrygd/beszel#2263](https://github.com/henrygd/beszel/issues/2263) | [Feature]: have a permalink for the search, filters or viewing settings | [#2339](https://github.com/henrygd/beszel/pull/2339) |
| [henrygd/beszel#2494](https://github.com/henrygd/beszel/issues/2494) | [Feature]: Configurable default landing page per user | [#2858](https://github.com/henrygd/beszel/pull/2858) |
| [henrygd/beszel#2510](https://github.com/henrygd/beszel/issues/2510) | [Bug]: CPU Cores Chart does not have axis | [#2511](https://github.com/henrygd/beszel/pull/2511) |
| [henrygd/beszel#2515](https://github.com/henrygd/beszel/issues/2515) | [Feature]: Monitors table: show a toolbar with bulk actions when rows are selected | [#2706](https://github.com/henrygd/beszel/pull/2706) |
| [henrygd/beszel#2556](https://github.com/henrygd/beszel/issues/2556) | [Feature]: Add alert if packages are outdated | [#2698](https://github.com/henrygd/beszel/pull/2698) |
| [henrygd/beszel#2564](https://github.com/henrygd/beszel/issues/2564) | [Bug]: Windows update process doesn't seem to work any more | [#2618](https://github.com/henrygd/beszel/pull/2618) |
| [henrygd/beszel#2567](https://github.com/henrygd/beszel/issues/2567) | [Feature]: Show the Update tab also when the host is down | [#2601](https://github.com/henrygd/beszel/pull/2601) |
| [henrygd/beszel#2572](https://github.com/henrygd/beszel/issues/2572) | [Feature]: Option to hide Network Monitors on the system page | [#2607](https://github.com/henrygd/beszel/pull/2607) |
| [henrygd/beszel#2611](https://github.com/henrygd/beszel/issues/2611) | [Bug]: Binary byte values are labeled KB/MB/GB instead of KiB/MiB/GiB | [#2612](https://github.com/henrygd/beszel/pull/2612) |
| [henrygd/beszel#2634](https://github.com/henrygd/beszel/issues/2634) | [Feature]: Don't count deferred packages and categorize them as "phased" | [#2679](https://github.com/henrygd/beszel/pull/2679) |
| [henrygd/beszel#2663](https://github.com/henrygd/beszel/issues/2663) | [Feature]: Setting for default chart values (Average / Max 1 min) | [#2671](https://github.com/henrygd/beszel/pull/2671) |
| [henrygd/beszel#2670](https://github.com/henrygd/beszel/issues/2670) | [Bug]: OpenWrt install script missing ping_group_range fix for ICMP monitors | [#2678](https://github.com/henrygd/beszel/pull/2678) |
| [henrygd/beszel#2691](https://github.com/henrygd/beszel/issues/2691) | [Feature]: Historical CPU, memory and network charts for each container | [#2695](https://github.com/henrygd/beszel/pull/2695) |
| [henrygd/beszel#2718](https://github.com/henrygd/beszel/issues/2718) | [Feature]: make URLs in container/systemd logs clickable | [#2949](https://github.com/henrygd/beszel/pull/2949) |
| [henrygd/beszel#2726](https://github.com/henrygd/beszel/issues/2726) | [Feature]: Raise max limit for load average alert thresholds (currently capped at 100 in UI) | [#2918](https://github.com/henrygd/beszel/pull/2918) |
| [henrygd/beszel#2787](https://github.com/henrygd/beszel/issues/2787) | [Feature]: add Core/Threads count column to to main view | [#2855](https://github.com/henrygd/beszel/pull/2855) |
| [henrygd/beszel#2813](https://github.com/henrygd/beszel/issues/2813) | [Feature]: 🚀 Add system TCP connection state metrics (ss -s style) | [#2796](https://github.com/henrygd/beszel/pull/2796) |
| [henrygd/beszel#2856](https://github.com/henrygd/beszel/issues/2856) | [Bug]: The Beszel favicon does not appear in Safari browser tabs on macOS. | [#2857](https://github.com/henrygd/beszel/pull/2857) |
| [henrygd/beszel#2889](https://github.com/henrygd/beszel/issues/2889) | [Bug]: Long container image names hide the image update indicator | [#2895](https://github.com/henrygd/beszel/pull/2895) |
| [henrygd/beszel#2909](https://github.com/henrygd/beszel/issues/2909) | [Bug]: 1-minute charts repeatedly replace SVG elements and can build up gigabytes of DOM memory | [#2910](https://github.com/henrygd/beszel/pull/2910) |
| [henrygd/beszel#2932](https://github.com/henrygd/beszel/issues/2932) | Notification URL filter permits readonly requests to 198.18.0.0/15 | [#2933](https://github.com/henrygd/beszel/pull/2933) |
| [henrygd/beszel#2934](https://github.com/henrygd/beszel/issues/2934) | [Bug]: Non-admin can add another account to a system on create and inject a fake system into its dashboard | [#2938](https://github.com/henrygd/beszel/pull/2938) |
| [henrygd/beszel#2940](https://github.com/henrygd/beszel/issues/2940) | [Bug]: Minor visual bug: Delayed rendering and layout shift on system details page | [#2942](https://github.com/henrygd/beszel/pull/2942) |
| [henrygd/beszel#2944](https://github.com/henrygd/beszel/issues/2944) | [Bug]: False image update indicator when RepoDigests contains only the platform manifest digest | [#2945](https://github.com/henrygd/beszel/pull/2945) |
| [henrygd/beszel#2946](https://github.com/henrygd/beszel/issues/2946) | [Bug]: Install on Alpine Linux fail | [#2948](https://github.com/henrygd/beszel/pull/2948) |
| [henrygd/beszel#2957](https://github.com/henrygd/beszel/issues/2957) | [Bug]: NAT64 addresses let a non-admin notification reach internal IPv4 addresses | [#2958](https://github.com/henrygd/beszel/pull/2958) |
| [henrygd/beszel#2756](https://github.com/henrygd/beszel/issues/2756) | Show Btrfs scrub status in Storage Pools | [#2986](https://github.com/henrygd/beszel/pull/2986) |
| [henrygd/beszel#3000](https://github.com/henrygd/beszel/issues/3000) | ICMP monitors report 100% loss for devices that pad echo replies | [#3001](https://github.com/henrygd/beszel/pull/3001) |
| [henrygd/beszel#3006](https://github.com/henrygd/beszel/issues/3006) | All Containers hides current containers after a page refresh | [#3010](https://github.com/henrygd/beszel/pull/3010) |
| [henrygd/beszel#836](https://github.com/henrygd/beszel/issues/836) | Show the time of the last agent report for offline systems | [#2000](https://github.com/henrygd/beszel/pull/2000) |
| [henrygd/beszel#1876](https://github.com/henrygd/beszel/issues/1876) | Show the last report time in the dashboard | [#2000](https://github.com/henrygd/beszel/pull/2000) |
| [henrygd/beszel#2124](https://github.com/henrygd/beszel/issues/2124) | Show container counts in the Systems overview | [#2125](https://github.com/henrygd/beszel/pull/2125) |
| [henrygd/beszel#2928](https://github.com/henrygd/beszel/issues/2928) | DNF package updates unavailable when a repository cannot be read | [#3014](https://github.com/henrygd/beszel/pull/3014) |
| [henrygd/beszel#2975](https://github.com/henrygd/beszel/issues/2975) | Prefer hybrid post-quantum SSH key exchange | [#3055](https://github.com/henrygd/beszel/pull/3055) |
| [henrygd/beszel#3016](https://github.com/henrygd/beszel/issues/3016) | macOS battery readings lost when the charger returns invalid XML | [#3017](https://github.com/henrygd/beszel/pull/3017) |
| [henrygd/beszel#3034](https://github.com/henrygd/beszel/issues/3034) | Heartbeat errors can expose the ping URL | [#3035](https://github.com/henrygd/beszel/pull/3035) |
| [henrygd/beszel#3059](https://github.com/henrygd/beszel/issues/3059) | Apply container exclusions to log and inspect requests | [#2973](https://github.com/henrygd/beszel/pull/2973), [#3060](https://github.com/henrygd/beszel/pull/3060) |
| [henrygd/beszel#907](https://github.com/henrygd/beszel/issues/907) | Publish FreeBSD and OpenBSD hub builds | [#2613](https://github.com/henrygd/beszel/pull/2613) |
| [henrygd/beszel#1960](https://github.com/henrygd/beszel/issues/1960) | Rescale the Y axis after filtering charts | [#3069](https://github.com/henrygd/beszel/pull/3069) |

## Fork-only changes

- Named Vial: binaries `vial` / `vial-agent`, images `ghcr.io/mleczakm/vial` / `ghcr.io/mleczakm/vial-agent`
  (`-nvidia`, `-intel`, `:alpine`, `:slim` variants), new logo and favicon, UI and notification texts.
- 1:1 migration from Beszel: an existing `beszel_data` / `/var/lib/beszel-agent` / `~/.config/beszel` is
  reused; `VIAL_*` env vars are read before `BESZEL_*`; agent `update` restarts `vial-agent` or `beszel-agent` services.
- Agents send `X-Vial` on WebSocket connect; the hub accepts `X-Vial` and Beszel's `X-Beszel`.
- `update` commands and the hub's "new version" check use [mleczakm/vial releases](https://github.com/mleczakm/vial/releases).
- Install scripts and Add System snippets install Vial; Homebrew, Scoop, WinGet and Debian packages are not published.
- Footer links to Beszel and to [suppi.pl/mleczakm](https://suppi.pl/mleczakm).
- An agent in Docker can read the LXC guest's RAM limit and usage from an explicitly mounted memory cgroup. [Related Beszel issue #176](https://github.com/henrygd/beszel/issues/176), [original PR #2285](https://github.com/henrygd/beszel/pull/2285)
- Docker images ship a built-in `HEALTHCHECK` (hub and every agent variant): a 60-second exec-form probe that stats a
  file or makes one loopback request, with a faster 5-second interval during start-up. `vial health` no longer needs
  `--url` (defaults to `http://127.0.0.1:8090`). See the [Healthchecks guide](docs/en/guide/healthchecks.md).
- A Security alert that detects attacks and possible break-ins from container and login logs. The agent scans only while
  the alert is enabled and never sends log text to the hub. See the [Security Alerts guide](docs/en/guide/security-alerts.md).
- No built-in third-party update mirror: Beszel's `gh.beszel.dev` default is removed. `--china-mirrors` / `--mirror`
  need an explicit proxy you trust (`VIAL_MIRROR_HOST` for `vial` / `vial-agent update`), because a mirror serves
  both the archive and its checksum.

## Release notes

The tag workflow publishes the matching `## Vial X.Y.Z` section from [the changelog](supplemental/CHANGELOG.md).
Include fork changes and upgrade instructions there. Preview the GitHub description with
`python3 scripts/release-notes.py X.Y.Z --from-changelog`. A missing, empty or duplicate entry stops GoReleaser.

## Security review

Every PR merged into Vial is read for security before merging: no new dependencies except from known upstream
modules, no new outbound hosts, no TLS/auth weakening, and a check of `exec`, file-permission, install-script and
HTML-injection changes. A PR that fails this review is not ported.

## Wire format

Beszel's agent/hub CBOR messages identify fields by numeric key. Several upstream PRs picked keys that collide with
each other or with fields already in `main`. Vial keeps upstream's keys as they are and gives every field it adds
(or has to move) a key from 100 up, so they cannot collide with keys Beszel allocates later:
`GpuMemUsed` 100, `GpuMemTotal` 101, `CpuFreqs` 102 (moved from 41, which collided with `MemBytes`),
`CombinedData.Security` and `DataRequestOptions.SecurityScan` 100, `BandwidthBytesSent/Recv` 103/104, `SwapPct` 105 (Info) and 106 (Stats), and the keys of #2796, #2696 and #2029.
A unit test (`TestCborKeysAreUnique` in `internal/entities/system`) fails if any of these structs uses a key twice, so a merge cannot reintroduce a collision unnoticed.
