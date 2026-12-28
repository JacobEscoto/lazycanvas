# LazyCanvas

LazyCanvas is a lightweight, student-focused Canvas LMS client built with **Go**, **Wails v3**, and **Svelte**. It offers both a native desktop interface and a companion CLI `lzc` sharing the same core logic.

## Features

- **Courses & Assignments:** Browse active courses and retrieve course assignments with due dates and details.
- **Unified Inbox:** Combines Canvas activity stream notifications (graded submissions, announcements, messages, discussions) and upcoming events, sorted chronologically.
- **Unread-First Triage:** Filter inbox notifications by `all`, `upcoming`, `graded`, or `announcements`, focusing on unread items.
- **External Links:** Open Canvas URLs and links inside messages directly in your default system browser via Wails runtime.
- **Scriptable CLI:** Supports `--json` output across commands for piping into tools like `jq` or shell scripts.

## Getting Started

Requirements: Go, Node.js, Wails v3 CLI, and a Canvas LMS instance URL and personal Access Token.

### Build the CLI
```bash
go build -o ./bin/lzc ./cli
```

### Run the Desktop App
```bash
wails3 dev
```
