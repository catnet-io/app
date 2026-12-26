# CatNet Scanner Architecture

This document describes the architectural transition and the current technical stack of **CatNet Scanner**, evolving from a legacy C implementation to a modern Go/Web stack.

## 1. Architectural Paradigm
CatNet Scanner uses **Wails**, which bridges a native Go backend with a modern web frontend. This architecture delivers the performance of a systems language (Go) combined with the UI flexibility of Web technologies (React).

```mermaid
graph LR
    A[React/Vite UI] <-->|IPC / Wails Runtime| B[Go Backend]
    B --> C[ICMP / Syscalls / Net API]
    C --> D[Network Infrastructure]
```

## 2. Go Backend

Scanning lives in [`engine`](https://github.com/catnet-io/engine). This repository only connects it to
the interface:

- `handlers/`: the functions that the interface calls, one file per domain.
- `internal/inventory/`: names services and vendors, and marks sensitive ports.
- `internal/store/`: scan history in SQLite. It upgrades databases created by older versions.
- `internal/diff/`: compares two scans. It reports only what both had the chance to see, so a stopped
  scan or a different list of ports does not produce false changes.

## 3. IPC and Frontend

Wails generates JavaScript bindings for the methods of the `App` struct. There is no REST API.

- `StartScan` returns the finished scan, already saved and compared with the previous one.
- While it runs, the events `scan_host`, `scan_progress`, and `scan_warning` feed the live view.
- `ExportScan` opens the native save dialog and writes the file in Go.

## 4. Legacy C Code
O diretório `legacy_c/` contém a implementação original em C/Raylib do CatNet Scanner. Este código não é mais compilado pelo sistema de build atual e está mantido apenas para referência histórica. Consultar a branch `legacy/c-raylib` para histórico de commits.
