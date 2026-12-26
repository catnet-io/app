# AGENTS.md — catnet-io/app

This file provides persistent context for AI coding agents working in the `catnet-io/app` repository.

---

## What this repository is

`catnet-io/app` is the cross-platform (desktop & mobile) GUI for CatNet.
Built with Wails v2 (Go backend) + React/TypeScript (frontend).
It is a pure consumer of `catnet-io/engine` — it contains zero scanning logic.

**Module path:** `github.com/catnet-io/app`  
**Binary name:** `catnet-app` (defined in `wails.json`)  
**Go version:** 1.26.4  
**Engine dependency:** `github.com/catnet-io/engine` (see `go.mod`)  
**Frontend:** React + TypeScript, bundled by Bun

---

## Architecture

```
app.go                    ← Wails App struct, startup(), all method bindings
  ├── handlers/           ← one file per domain, called by the interface
  │   ├── scan.go         StartScan(), StopScan(), CountTargets(), GetPortLists()
  │   ├── history.go      GetScans(), GetScan(), DeleteScan(), scan profiles
  │   ├── export.go       ExportScan()
  │   ├── network.go      GetNetworks()
  │   └── quicktools.go   CheckHost()
  └── internal/
       ├── inventory/      service names, vendors, sensitive ports, port lists
       ├── store/          SQLite scan history
       └── diff/           what changed between two scans

frontend/src/
  ├── App.tsx             state: running scan, open scan, history
  ├── style.css           color tokens and all styles
  ├── lib/                pure functions, with tests (`bun test`)
  └── components/
       ├── ScanBar.tsx        target, ports, Scan and Stop
       ├── History.tsx        list of saved scans
       ├── StartView.tsx      networks this computer is connected to
       ├── ScanView.tsx       a running or saved scan: tabs, filter, export
       ├── HostsTable.tsx, HostPanel.tsx, ServicesView.tsx, ChangesView.tsx
```

### Engine API used

This app uses `pkg/scan.Engine.ScanStream` (channel-based API) from `catnet-io/engine`.
Events flow: `ScanStream` → `chan events.Event` → goroutine drains channel →
`runtime.EventsEmit` → Wails WebSocket → React frontend. The events only feed the live view:
`scan_host`, `scan_progress`, and `scan_warning`. The result of a scan is what `StartScan` returns.

Do NOT add a second event path. Do NOT call `engine.StartScan` (callback API) from here.

### Visual identity

The app is a work tool. It puts first what its user needs: which hosts answered, what they are,
which services they offer, what deserves attention, and what changed.

- Colors and typefaces are the ones of the website. The tokens are at the top of
  `frontend/src/style.css`, for the light and dark themes. Do not use other color values.
- Each color has one meaning. Accent: brand, focus, and selection. Amber: a sensitive service, always
  with a "!". Violet: new or changed. Red: failures and deletion only. Never use color alone.
- "Sensitive" is not "vulnerable". The list of ports and reasons is in `internal/inventory` and must
  stay equal to the one in `catnet-io/tui`.
- No glow, glass effects, gradients, or decorative panels, and no debug log on the screen.
- `.jules/palette.md` has the accessibility lessons learned.

---

## Hard rules — never violate

1. **No scanning logic in this repository.** All scanning happens in `catnet-io/engine`.
2. **Do not sanitize `ScanProfile` in `app.go`.** The engine calls `profile.Sanitize()`
   internally. Double sanitization causes silent divergence. Remove any manual bounds checks
   on `Concurrency` or `TimeoutMs` from Go code.
3. **No CGO.** `wails build` handles platform-specific linking; do not introduce CGO manually.
4. **English only** in all Go source files and Wails bindings.
5. **No local `replace` directives in `main` branch.** Use `scripts/dev-replace.sh`.
6. **Do not add features to `pkg/store` or `pkg/diff` in `catnet-io/engine`.**
   These packages are migrating to `internal/store` and `internal/diff` in this repository.
7. **`.archive-notice.md` belongs in `docs/`.** Do not put archive notices in the root.
8. **NEVER replace `bun` with `npm`, `yarn`, or `pnpm`.** Always use `bun` (`bun install`, `bun run build`, `bun test`, `bun dev`) for all JS/TS package management and execution.
9. **`CHANGES.md` is deprecated.** All changelog entries go to `CHANGELOG.md` only.

---

## Conventions

### Commit messages — Conventional Commits

```
feat(scanner): add host side panel on row click
fix(app): remove duplicate ScanProfile sanitization
chore(deps): update engine to v0.5.1
refactor(app): extract scan handler to handlers/scan.go
style(frontend): use the accent token in ScanBar
```

Scopes: `scanner`, `history`, `diff`, `export`, `quicktools`, `network`, `app`,
`frontend`, `deps`, `ci`, `docs`.

### Changelog — Keep a Changelog

Update `CHANGELOG.md` under `[Unreleased]` for every behavioral change.
`CHANGES.md` is deprecated — do not add entries there.

### Frontend conventions

- TypeScript strict mode — no `any` types.
- All Wails backend calls via the generated bindings in `frontend/wailsjs/`.
- Do not call `fetch()` or `axios` for backend data — use Wails runtime only.
- Use the CSS variables of `frontend/src/style.css` for all color values.
- Components live in `frontend/src/components/` — one file per view.

---

## CI requirements — all must pass before merge

- Go: `go build ./...`, `go vet ./...`
- Frontend: `cd frontend && bun run build && bun test`
- Wails: `wails build` (on release PRs)
- Security: `semgrep`, `snyk`, `govulncheck` (configured as required checks)

---

## catnet-scanner — Session Summary (Legacy Context)

### Goal
- Harden `mendsec/catnet-scanner` with DevSecOps practices (SHA pinning, permissions, Semgrep SAST) and automate signed PRs from `develop` to `main` via SSH-signed commits on `develop-signed`.

### Constraints & Preferences
- **Package Manager**: NEVER replace `bun` with `npm`, `yarn`, or `pnpm`. Always use `bun` (`bun install`, `bun run build`, `bun test`, `bun dev`) for all JS/TS package management and execution.
- PR author must be `github-actions[bot]` (not `mendsec`) so the user can review and merge.
- Commits on `develop-signed` must show **Verified** badge (SSH signing key added to GitHub account).
- Follow the pattern from the `mendsec/catnet` repo (`auto-merge-pr.yml` + `BOT_SSH_PRIVATE_KEY`).
- CI must work end-to-end: `catnet-core` private dependency must resolve in CI.

### Progress
#### Done
- All 4 workflows (`ci.yml`, `govulncheck.yml`, `release.yml`, `snyk.yml`): added `permissions: contents: read` (with override on `release` job to `write`), pinned 14 third-party actions by commit SHA.
- Removed floating tags (`@v4`, `@v6`, `@v1`, `@master`, etc.) across all workflows.
- Created `.github/dependabot.yml` (weekly schedule, github-actions ecosystem).
- Created `.github/workflows/semgrep.yml` (SAST for Go + TS, pinned to `713efdd`).
- Created `.github/PULL_REQUEST_TEMPLATE.md` (Security, Accessibility, Testing, Risk sections).
- Updated `CONTRIBUTING.md` with full DevSecOps Guide.
- Created `.github/workflows/signed-merge.yml` (triggers on push to `develop` and `workflow_dispatch`): SSH-signs commits via `git filter-branch -S`, pushes to `develop-signed`, closes old PRs, opens new PR to `main`.
- SSH signing key generated (no passphrase), added as `BOT_SSH_PRIVATE_KEY` secret, public key added to GitHub account as signing key.
- 4 dependabot PRs (#70–#73) approved and merged to `main`: updated `action-gh-release`, `setup-go`, `checkout`, `setup-bun` to latest versions.
- `GH_PAT` added as a Dependabot secret on `catnet-scanner` so dependabot-triggered CI can checkout private `catnet-core`.
- Aikido PR #63 closed as superseded (action pinning already done).
- Palette PR #62 merged to `develop`: table header keyboard accessibility (`tabIndex`, `onKeyDown`, `aria-sort`, `handleSortKeyDown`, `th:focus-visible` CSS).
- Changes from PRs #41 (empty state scanning message), #42 (scan input Enter key handler), #43 (progress bar ARIA attributes) applied directly to `develop` via commit `51f0764`.
- Remaining 18 palette PRs (#41–#60) closed as superseded.
- Signed-merge workflow sync step updated: handles divergent branches by merging `main` into `develop` instead of a plain fast-forward push.
- PRs #69, #74, #75, #76, #77 signed-merge completed: `develop-signed` → `main` (all 9 CI checks passed).

#### In Progress
- (none)

#### Blocked
- (none)

### Key Decisions
- Use SSH signing (`BOT_SSH_PRIVATE_KEY`) instead of GPG — matches the proven catnet repo pattern.
- Use `GITHUB_TOKEN` for PR creation — makes the author `github-actions[bot]`.
- The `if: github.actor != 'github-actions[bot]'` guard prevents re-triggering loops on the signed push.
- Proxy packages in catnet-core bridge import gap rather than restructuring catnet-scanner's code.
- Dependabot PRs merged despite CI infra failures (secrets not available to dependabot actor); `GH_PAT` added as Dependabot secret to fix long-term.
- Palette a11y improvements consolidated into a single merged PR (#62) + direct commits instead of 19 conflicting PRs.

### Next Steps
1. Remove the `GH_PAT` secret if no longer needed elsewhere.
2. Continue monitoring signed-merge automation for regressions on future `develop` pushes.

### Critical Context
- The `GITHUB_TOKEN` restriction ("GitHub Actions is not permitted to create or approve pull requests") is a repo-level setting that the user enabled — both REST and GraphQL now work.
- `git filter-branch -S` rewrites all commits from `origin/main..HEAD` with the SSH signing key.
- Commits on `develop-signed` branches show `verified: true` for all rewritten commits.
- The `actions/checkout@v4` deprecation warning (Node 20 → 24) is cosmetic.
- `GH_PAT` Dependabot secret was created on the repo settings page to allow dependabot-triggered CI to access private `catnet-core`.
- The signed-merge sync step now uses `git merge origin/main` instead of `git push origin origin/main:develop` to handle divergent branches.

### Relevant Files
- `.github/workflows/signed-merge.yml`: signed-merge automation with updated sync step (merge instead of fast-forward push)
- `.github/workflows/ci.yml`: CI with SHA-pinned actions, permissions, and `GH_PAT` for catnet-core checkout
- `.github/workflows/govulncheck.yml`: vulnerability scanning with SHA-pinned actions
- `.github/workflows/release.yml`: release with explicit `contents: write` override on release job
- `.github/workflows/snyk.yml`: Snyk scanning, switched `@master` to `@v1.0.0`
- `.github/workflows/semgrep.yml`: SAST workflow
- `.github/dependabot.yml`: weekly dependabot config
- `.github/PULL_REQUEST_TEMPLATE.md`: PR template with DevSecOps checklist
- `CONTRIBUTING.md`: appended DevSecOps Guide section
- `mendsec/catnet-core` repo: `/pkg/scan`, `/pkg/events`, `/pkg/export`, `/pkg/profile`, `/pkg/results` — proxy packages added for catnet-scanner compatibility
- `frontend/src/App.tsx`: monolithic component with keyboard-accessible sortable table headers, scan input Enter key, progress bar ARIA, and dynamic empty state message
