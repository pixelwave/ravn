# What the RAVN node agent records and reports

The agent keeps the latest sample of each enabled sensor in memory and sends that snapshot when Home Assistant polls it. It does not keep a metrics history. Home Assistant keeps the state from its last poll.

Update this file when the agent starts or stops recording a field, sensor, file, or advertisement.

## Where data lives

In memory, for the life of the process:

- The latest sample of each enabled sensor, plus the previous CPU and disk counters used to compute the next rate.
- The machine name.
- The last GitHub update check: installed version, latest version, release notes, check time, and whether checks are configured.
- The last sample error for each sensor, kept so the same failure is not logged on every loop.

Read when a poll arrives, and not kept as a sample:

- Addresses.
- Operating system version, from `/etc/os-release`. If that file is missing, `/usr/lib/os-release` is used. The string is the lowercase `ID` plus the most specific version: `DEBIAN_VERSION_FULL`, then `VERSION_ID`, then `VERSION`. area52 is `debian 13.8`. A file with no `ID` falls back to `PRETTY_NAME`.

On disk in `/etc/ravn`:

- `node_id`, `token`, `tls.crt`, and `tls.key`. Installing again keeps these.
- `config.json`: listen address (default `:8770`), which sensors are on, their intervals, and the update repository (`github_repo`, or `off` to disable checks).

`/var/lib/ravn` holds a staged binary only while an update is being installed. The helper removes it after install.

The token is never part of a readings payload or an mDNS advertisement.

## Reported on every poll

`GET /v1/readings` returns:

| Field | Meaning |
|---|---|
| `node_id` | Stable id from `/etc/ravn/node_id`. |
| `name` | Hostname. Refreshed when `/etc/hostname` changes. |
| `os_version` | Operating system version, such as `debian 13.8`. |
| `version` | Agent release stamped into the binary. |
| `ip.primary` | IPv4 on the interface of the IPv4 default route. |
| `ip.ipv4` | Other global IPv4 addresses. |
| `ip.ipv6` | Global IPv6 addresses. |
| `catalog` | Every sensor, including ones that are off. |
| `readings` | Latest sample of each enabled sensor, plus the machine name and `os_version`. |
| `update.latest` | Latest release that included this architecture's binary and `SHA256SUMS`. |
| `update.notes` | Release notes from that check. |
| `update.configured` | Whether update checks are turned on. |

Loopback, link-local, and `docker`, `br-`, `veth`, and `virbr` interfaces are skipped.

`GET /v1/identity` returns `node_id`, `name`, `os_version`, `version`, `api` (currently `1`), `fingerprint` (certificate), and the same `ip` object.

`GET /v1/update` returns the full cached check: `installed`, `latest`, `notes`, `checked_at`, and `configured`.

`GET /v1/catalog` returns the sensor catalog only.

Each catalog entry can include `id`, `name`, `unit`, `device_class`, `state_class`, `icon`, `controllable`, `enabled`, `available`, `precision`, `interval_s` (controllable sensors only), and `members`.

Each reading includes `available`, and when present `value` or `text`, `attributes`, and `ts` (UTC, RFC3339).

mDNS service `_ravn._tcp` advertises the hostname, port `8770`, and TXT `id`, `ver`, `fp`, and `path=/v1`.

## Sensors

Machine name, address, and OS version are always on. They have no interval. The name and `os_version` are included in `readings` and as top-level fields. The address is the top-level `ip` object, not a `readings` entry. The catalog id for the operating system is `os_version` (name "OS version").

The six sensors below ship disabled. A disabled sensor is not sampled, and its last sample is dropped. Intervals must be from 1 to 86400 seconds.

| Id | Name | Reports | Default interval | Source |
|---|---|---|---|---|
| `cpu_temp` | CPU temperature | One value in °C. | 30s | hwmon `coretemp`, `k10temp`, or `cpu_thermal`. Prefers the input labeled `Tctl` or `Package id 0`, then a label containing `CPU` or `Tdie`. |
| `disk_write_bps` | Disk write rate | One host-wide rate in bytes/sec. | 10s | Sum of sectors written on whole disks (`sd`, `vd`, `hd`, `xvd`, `nvme`, `mmcblk`), times 512. Partitions, loop, ram, and device-mapper names are skipped. Inside a container, cgroup `io.stat` `wbytes` is used instead. The first sample is unavailable. |
| `cpu_percent` | CPU utilization | One host-wide percent. | 15s | The aggregate `cpu ` line in `/proc/stat`. Idle and iowait count as not busy. The first sample is unavailable. |
| `memory_percent` | Memory used | One percent. | 30s | `(MemTotal - MemAvailable) / MemTotal` from `/proc/meminfo`. |
| `load` | Load | Text `1m 5m 15m`, plus attributes `load_1m`, `load_5m`, and `load_15m`. | 15s | `/proc/loadavg`. |
| `fans` | Fans | One rpm value per hwmon `fan*_input`. | 30s | Member id `fan_<chip>_<hwmon>_<n>`, name `Fan <chip> <n>`. The catalog lists those members on the parent. No fan inputs means the sensor is unavailable. |

A missing temperature chip is reported as unavailable. Turning `fans` off drops every fan member sample.
