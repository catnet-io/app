# Changelog

All notable changes to CatNet Scanner will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Services view: each open service with the hosts that offer it, sensitive ones first.
- Services such as Telnet, remote desktop, and databases are marked as sensitive, with the reason.
- Changes view: hosts that are new, gone, or have different ports since the previous complete scan of the same target.
- Panel with the details of a host, links to open its web pages, and a check of the host at that moment.
- Filter by name, address, service, or vendor.
- Choice of ports: quick, common, or a custom list.
- The start page lists the networks this computer is connected to.
- Light theme, which follows the system.
- Scan history, with export to CSV or JSON and a confirmation before deleting.

### Changed
- Redesigned the whole interface. It lists only the hosts that answer and no longer shows a debug log.
- Exports include the vendor.
- Updated `engine` to 0.8.0-rc.3, which finds hosts that ignore ping and keeps the results that were ready when a scan is stopped.
- CI: each pull request builds the app on Linux, Windows, and macOS, opens it, and runs a scan through the interface.
- CI: jobs run with the minimum token permissions, tools are pinned to exact versions, and unformatted code or a drop below the minimum test coverage fails the build.
- Releases: a tag is refused when it is not SemVer, is not on `main`, or has no changelog section. Release candidates are marked as pre-releases.
- Release builds use the Wails version from `go.mod` and no longer check out the engine source.
- Replaced the previous cat artwork with the CatNet lynx logo in the application icon and interface.
- Clarified cross-platform (Desktop & Mobile) scope in `AGENTS.md` and `README.md`.

### Security
- Updated Wails to 2.13.0 and Echo to 4.16.3, which fix known vulnerabilities.

### Fixed
- Every host appeared as offline and without open ports, because the interface read the wrong fields and the engine received no ports to test.
- The vendor column was always empty.
- Stopping a scan left the interface stuck in "Scanning". Now it keeps what was found, and the history marks the scan as stopped.
- Comparisons no longer report addresses that never answered as new or gone.
- Replaced the leftover `catnet_scanner_wails` page title with `CatNet`, and pointed the issue template link to this repository.

## [0.5.0] - 2026-07-16

### Added
- **App**: Local persistence support copying `internal/store` (SQLite) and `internal/diff` comparator from engine.
- **App**: Subdirectory `handlers/` grouping domain-specific logic.

### Changed
- **App**: Refactored `app.go` to delegate all actions to `handlers` package.
- **App**: Upgraded Go directive to `1.26.4` and `engine` dependency to `v0.5.1`.
- **App**: Moved `.archive-notice.md` to `docs/legacy-c-notice.md`.
- **App**: Consolidated `CHANGES.md` into `CHANGELOG.md`.
- **Security**: Removed duplicate input sanitization logic from `app.go` (now correctly delegated to `engine` profile sanitization).

## [0.4.1] - 2026-06-01

### Security
- Fixed race condition on `cancelScan` — now protected by `sync.Mutex`.
- Fixed XML injection in `ExportXML` via `encoding/xml` marshalling.
- Fixed CSV injection in `ExportCSV` via `encoding/csv` + `sanitizeCSVField`.
- Added `validateIPv4` gate to all public network functions.
- Added hard cap of 256 on `MaxThreads` in `StartScan`.
- Sanitized export file path with `filepath.Clean` + `filepath.Ext`.
- Validated `ScanConfig` fields in `app.go` before delegating to scanner.

### Added
- `pkg/exporter` package with `ExportJSON`, `ExportCSV`, `ExportXML`.
- `pkg/scanner/os_windows.go` and `os_posix.go` build-tag separation.
- Go test suite: `utils_test.go`, `net_test.go`, `scan_test.go`,
  `exporter_test.go`.
- CI workflow: `go vet` + `go test -race` on Windows with CGO.
- Release workflow: multiplataform binaries on tag push.
- `govulncheck` weekly security scan workflow.
- Snyk security scan workflow for Go and frontend dependencies.
- Dependabot for Go modules, npm/Bun, and GitHub Actions.
- `LICENSE` (MIT), `CONTRIBUTING.md`, `SECURITY.md`.
- Inline IP Range validation in frontend with accessibility attributes.
- `docs/ci_troubleshooting/` CI/CD debugging history.
- `CHANGELOG.md` (this file).

### Changed
- Export format detection uses `filepath.Ext` (case-insensitive).
- Default export format changed to JSON.
- Go toolchain: 1.23.0 → 1.25.10.
- `golang.org/x/crypto`: v0.33.0 → v0.52.0.
- `golang.org/x/net`: v0.35.0 → v0.54.0.
- `golang.org/x/sys`: v0.30.0 → v0.45.0.
- `golang.org/x/text`: v0.22.0 → v0.37.0.
- React: 18.3.1 → 19.2.6.
- Vite: 5.4.21 → 8.0.14.
- TypeScript: 5.9.3 → 6.0.3.
- `@vitejs/plugin-react`: 4.7.0 → 6.0.2.
- `tsconfig.json`: `moduleResolution` → `Bundler`, `esModuleInterop: true`.
- `validateIPv4`: loopback (127.x.x.x) now explicitly allowed.
- `scan_test.go`: `time.Sleep` replaced by `select`+`time.After` timeout.
- `wails.json`: author email anonymized to `contact@catnet-scanner.dev`.

### Removed
- `MANUAL.md` (consolidated into `ARCHITECTURE.md`).
- `docs/PR_DRAFT_v0.2.0.md`.
- `frontend/package.json.md5`.
- Commented-out local `replace` directive from `go.mod`.
- Broken `@font-face` Nunito reference from `style.css`.
- Dead `Activity` import from `App.tsx`.
- Inline CSV/XML/TXT formatting from `app.go`.

## [0.4.0] - 2026-05-31

### Added
- Initial public release: Go/Wails/React architecture.
- Parallel scan engine with goroutines.
- Cyberpunk glassmorphism UI with Nyan Cat progress bar.
- Smart auto-detect of primary network interface subnet.
- Export to JSON, CSV, and XML.
- Multiplataform release binaries via GitHub Actions.

[Unreleased]: https://github.com/mendsec/catnet_scanner/compare/v0.4.1...HEAD
[0.4.1]: https://github.com/mendsec/catnet_scanner/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/mendsec/catnet_scanner/releases/tag/v0.4.0
