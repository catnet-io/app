# CatNet desktop app

[![Release](https://img.shields.io/github/v/release/catnet-io/app)](https://github.com/catnet-io/app/releases)
[![CI](https://github.com/catnet-io/app/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/catnet-io/app/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Scan a network in a window: see hosts appear as they answer, with their open ports, hostnames, and MAC
addresses, and export the results as JSON or CSV.

**[Website](https://catnet-io.github.io/)** · **[Documentation](https://catnet-io.github.io/docs/app/)** · **[Download](https://github.com/catnet-io/app/releases/latest)**

![A scan of a lab network: eleven hosts with their services, and the details of one of them](docs/screenshots/scan.webp)

*The version in development. The published one, 0.5.0, has the previous interface.*

> [!IMPORTANT]
> Scan only the hosts and networks you are explicitly authorized to test.

## Install

Download version 0.5.0 from [GitHub Releases](https://github.com/catnet-io/app/releases/latest):

| System | File |
|---|---|
| Windows (x86-64) | `catnet-windows.exe` |
| Linux (x86-64) | `catnet-linux`. Allow it to run with `chmod +x catnet-linux`. It needs GTK 3 and WebKitGTK 4.1. |
| macOS | No installable version yet ([#131](https://github.com/catnet-io/app/issues/131)) |

The files are not signed and have no published checksums.

## Use

These steps are for the version in development:

1. Choose one of your networks, or type a target: a network (`192.168.1.0/24`), a range
   (`192.168.1.10-50`), or one address.
2. Choose the ports to test: quick, common, or your own list. Then select **Scan**.
3. Select a host to see its details, open its web pages, or check it again.

| View | What it shows |
|---|---|
| **Hosts** | Every host that answered, with its name, services, vendor, and MAC address |
| **Services** | Each open service and the hosts that offer it |
| **Changes** | What is new, gone, or different since the previous complete scan of the same target |

A "!" marks a **sensitive** service, such as Telnet, remote desktop, or a database. It means "check who
can reach this", not that there is a vulnerability. Service names come from the port number.

Scans stay on your computer, in a SQLite database. Export any of them as CSV or JSON.

## Development

You need Go 1.26 or later, [Bun](https://bun.sh), and the [Wails](https://wails.io) command line in the version
used by `go.mod`:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
```

On Debian and Ubuntu, also run `sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev`.

```bash
wails dev                     # run with live reload
wails build                   # build into build/bin/
go test ./...                 # run after a build, which creates the frontend files
cd frontend && bun test       # tests of the interface
```

On Linux, add `-tags webkit2_41` to both `wails` commands.

| Where | What |
|---|---|
| `handlers/` | Functions that the interface calls |
| `internal/inventory/` | Service names, vendors, and sensitive ports |
| `internal/store/`, `internal/diff/` | Scan history and comparison |
| `frontend/src/` | Interface, in React and TypeScript |

Scanning lives in [`engine`](https://github.com/catnet-io/engine), not here.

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
