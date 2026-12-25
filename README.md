# catnet

[![Release](https://img.shields.io/github/v/release/catnet-io/catnet)](https://github.com/catnet-io/catnet/releases)
[![CI](https://github.com/catnet-io/catnet/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/catnet-io/catnet/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Find the live hosts on a network, see their open ports, hostnames, and MAC addresses, and export the
results as JSON, CSV, or XML. One program for Linux, macOS, and Windows, with no administrator rights
needed.

**[Website](https://catnet-io.github.io/)** · **[Install](https://catnet-io.github.io/install/)** · **[Command reference](https://catnet-io.github.io/docs/cli/)** · **[Recipes](https://catnet-io.github.io/docs/recipes/)**

```console
$ catnet scan 192.168.10.0/27
  192.168.10.1  gateway.lab  02-42-AC-10-00-01  ALIVE  80, 443
  192.168.10.12  nas.lab  02-42-AC-10-00-0C  ALIVE  22, 139, 445
  192.168.10.20  web-01.lab  02-42-AC-10-00-14  ALIVE  22, 80, 443
```

*Excerpt: addresses that did not answer are also listed, as `DEAD`.*

> [!IMPORTANT]
> Scan only the hosts and networks you are explicitly authorized to test.

## Install

This README describes the latest final release, 0.6.0. The next one, 0.7.0, is ready for testing: see
[Test the next version](#test-the-next-version).

**Homebrew**

```bash
brew install catnet-io/tap/catnet
```

**Scoop (Windows)**

```powershell
scoop bucket add catnet https://github.com/catnet-io/scoop-bucket
scoop install catnet
```

**Go 1.26 or later**

```bash
go install github.com/catnet-io/catnet/cmd/catnet@latest
```

**Download:** get the file for your system from [GitHub Releases](https://github.com/catnet-io/catnet/releases/latest)
and compare it with `checksums.txt`. The programs are not signed yet, so macOS and Windows may block
them: see [how to allow them](https://catnet-io.github.io/docs/install/).

On Linux and macOS, version 0.6.0 needs the system's `ping` command. Minimal containers may not have it.

### Test the next version

[0.7.0-rc.2](https://github.com/catnet-io/catnet/releases/tag/v0.7.0-rc.2) is a release candidate. It finds
hosts that ignore pings, works without the `ping` command, and keeps the results of an interrupted JSON
scan. The [changelog](CHANGELOG.md) has the full list. In Homebrew and Scoop, candidates come in a
separate package, `catnet-beta`, which moves to the final version when that comes out. Uninstall `catnet`
before you install it, because both use the same command name.

```bash
brew install catnet-io/tap/catnet-beta                                # Homebrew
go install github.com/catnet-io/catnet/cmd/catnet@v0.7.0-rc.2         # Go
```

```powershell
scoop bucket add catnet https://github.com/catnet-io/scoop-bucket     # Scoop
scoop install catnet-beta
```

You can also [download it](https://github.com/catnet-io/catnet/releases/tag/v0.7.0-rc.2).

Found a problem? [Open an issue](https://github.com/catnet-io/catnet/issues/new).

## Usage

```bash
catnet scan                                  # the networks you are connected to
catnet scan 192.168.1.0/24 10.0.0.1-10       # networks, ranges, and single addresses
catnet scan 192.168.1.0/24 --ports 22,8080   # choose the TCP ports
catnet scan 192.168.1.0/24 --no-ports        # only find hosts
```

The default ports are 22, 80, 139, 443, 445, and 3389. Run `catnet scan --help` for concurrency and
timeouts.

### Use the results in scripts

Results go to standard output. Progress and errors go to standard error.

```bash
catnet scan 192.168.1.0/24 --format json --quiet | jq -r '.devices[] | select(.isAlive) | .ip'
```

Save a scan, then convert it to CSV or XML:

```bash
catnet scan 192.168.1.0/24 --format json --output scan.json
catnet export scan.json --format csv --output scan.csv
```

In version 0.6.0, `scan --output` needs `--format json`, and `export` needs `--output`. Version 0.7.0
needs neither.

## Output Reference
The JSON output contains the following structure:
| Field | Type | Description |
|---|---|---|
| `schemaVersion` | string | The version of the JSON schema (e.g., "2.0.0") |
| `startTime` | string | ISO 8601 timestamp when the scan started |
| `endTime` | string | ISO 8601 timestamp when the scan completed |
| `total` | int | Total number of IP addresses scanned |
| `alive` | int | Total number of hosts found alive |
| `incomplete` | boolean | From version 0.7.0: present and `true` when the scan was interrupted or timed out |
| `devices` | array | List of scanned devices with their details |

Device fields:
| Field | Type | Description |
|---|---|---|
| `ip` | string | IPv4 address |
| `isAlive` | boolean | True if the host responded to ping |
| `hostname` | string | Reverse DNS hostname |
| `mac` | string | MAC address (if on local subnet) |
| `openPorts` | array[int] | List of open ports discovered |

Fields that guess the system and device type can also appear. The
[output reference](https://catnet-io.github.io/docs/output/) describes every field.

## Exit Codes
| Code | Description |
|---|---|
| `0` | Success |
| `1` | Input error (invalid targets, flags or output path) |
| `2` | Runtime error (engine failure or export failure) |
| `130` | Interrupted (cancelled by signal, e.g., Ctrl+C) |

## Known limitations

CatNet is not at 1.0 yet. In version 0.6.0:

- Hosts that ignore pings show as `DEAD`, and their ports are not checked. Windows ignores pings by
  default. Fixed in 0.7.0.
- Targets are IPv4 addresses. IPv6, hostnames, and UDP ports are not supported.

See the [full list](https://catnet-io.github.io/docs/limitations/), with the issue that tracks each one.

## Development

With Go 1.26.5 or later:

```bash
go build ./cmd/catnet
go test ./...
```

This repository holds only the command line. Scanning lives in
[`engine`](https://github.com/catnet-io/engine). See the [architecture](docs/architecture.md).

## CatNet projects

| Repository | What it is |
|---|---|
| [catnet](https://github.com/catnet-io/catnet) | Command line, for people and scripts |
| [tui](https://github.com/catnet-io/tui) | Interactive terminal UI |
| [app](https://github.com/catnet-io/app) | Desktop app |
| [engine](https://github.com/catnet-io/engine) | Go library that does the scanning for all three |

## Contributing and security

- Read the [contributing guide](CONTRIBUTING.md). Pull requests go to `develop`.
- Report vulnerabilities privately, as described in the [security policy](SECURITY.md).

## License

[MIT](LICENSE)
