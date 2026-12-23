# CatNet desktop app

[![Release](https://img.shields.io/github/v/release/catnet-io/app)](https://github.com/catnet-io/app/releases)
[![CI](https://github.com/catnet-io/app/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/catnet-io/app/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Scan a network in a window: see hosts appear as they answer, with their open ports, hostnames, and MAC
addresses, and export the results as JSON or CSV.

**[Website](https://catnet-io.github.io/)** · **[Documentation](https://catnet-io.github.io/docs/app/)** · **[Download](https://github.com/catnet-io/app/releases/latest)**

![The scanner view with five hosts found on a lab network](docs/screenshots/scanner.webp)

*The version in development. In 0.5.0, the published one, the logo is different and there is no side
menu.*

> [!NOTE]
> The app receives only maintenance while development focuses on the
> [command line](https://github.com/catnet-io/catnet).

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

1. Type a range, such as `192.168.1.0/24`, or select the magnifying glass to fill in your own network.
2. Select **Start**.
3. Select a column heading to sort the hosts, or **Export** to save them.

### In development

Already in `develop`, for the next release:

- **History:** each scan is saved on your computer, in a SQLite database.
- **Comparison:** see what changed between two scans.
- **Vendor column:** the manufacturer, when the MAC address identifies it.

## Development

You need Go 1.26, [Bun](https://bun.sh), and the [Wails](https://wails.io) command line in the version
used by `go.mod`:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0
```

On Debian and Ubuntu, also run `sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev`.

```bash
wails dev                     # run with live reload
wails build                   # build into build/bin/
go test ./...                 # run after a build, which creates the frontend files
```

On Linux, add `-tags webkit2_41` to both `wails` commands. Wails 2.12.0 does not build the app with Go
1.27. If that is your version, set `GOTOOLCHAIN=go1.26.5`.

| Where | What |
|---|---|
| `handlers/` | Functions that the interface calls |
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
