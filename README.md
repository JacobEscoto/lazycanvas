# LazyCanvas

LazyCanvas is a lightweight, student-focused Canvas LMS client built with **Go**, **Wails v3**, and **Svelte**. It offers both a native desktop interface and a companion CLI `lzc` sharing the same core logic.

## Features

- **Courses & Assignments:** Browse active courses and retrieve course assignments with due dates, submission status, and details.
- **Course Files & Batch Downloads:** Browse downloadable files grouped by module and download selected files in parallel, optionally organized into module subfolders.
- **Grade Exports (`.xlsx`):** Export course assignments, statuses, scores, and spreadsheet formulas to Excel from either the CLI or desktop app.
- **Unified Inbox:** Combines Canvas activity stream notifications (graded submissions, announcements, messages, discussions) and upcoming events, with unread-first filtering (`all`, `upcoming`, `graded`, `announcements`).
- **Calendar & Next Actions:** Switch between Day, Week, and Month views in the desktop Calendar alongside a prioritized Next Actions queue (scoring pending and missing work by due date and points), or query it from the terminal with `lzc next` and `lzc calendar`.
- **Local JSON Cache:** File-based cache with TTL expiration and stale fallback so repeated views stay fast while `--refresh` and GUI refresh buttons pull fresh data.
- **Scriptable CLI & Shell Completion:** Supports `--json` and `--refresh` across commands, plus dynamic shell completion (`bash`, `zsh`, `fish`, `powershell`) backed by the local cache.
- **Desktop Settings & External Links:** Manage Canvas credentials and cache from the Settings panel, and open Canvas URLs directly in your default system browser. 
- **Auto-Updates:** Verify and install newer GitHub Releases with SHA-256 checksum validation directly from `lzc update` (use `--check` to check only) or from the desktop app on Linux AppImage builds.

## Getting Started

Requirements: Go, Node.js and pnpm, Wails v3 CLI, and a Canvas LMS instance URL and personal Access Token.

### Install Frontend Dependencies
```bash
cd frontend
pnpm install --frozen-lockfile
```

### Build the CLI
```bash
go build -o ./bin/lzc ./cli
```

### Run the Desktop App
```bash
wails3 dev
```

### Full Build
```bash
make build
```

`make build` builds the CLI and desktop app serially by design. Do not run both build phases concurrently.

## CLI Usage

```bash
# Configure Canvas credentials
lzc config init --url https://canvas.instructure.com --token <your-token>
lzc config check

# Courses and assignments
lzc courses list
lzc courses get <course-id>
lzc assignments list --course-id <course-id>
lzc assignments get <assignment-id> --course-id <course-id>

# Inbox and upcoming events
lzc inbox
lzc inbox --upcoming
lzc inbox --type graded

# Module files and batch downloads
lzc files
lzc files --course-id <course-id> --all --by-module --out ./downloads

# Export grades to Excel (.xlsx)
lzc export grades --course-id <course-id> --out ./grades.xlsx

# Cache management
lzc cache clear

# Global flags (available across commands)
lzc courses list --json
lzc courses list --refresh

# Prioritized next actions and calendar
lzc next --days 7 --limit 5
```

### Shell Completion
```bash
# Fish
lzc completion fish > ~/.config/fish/completions/lzc.fish

# Bash
lzc completion bash > ~/.local/share/bash-completion/completions/lzc

# Zsh
lzc completion zsh > "${fpath[1]}/_lzc"

# PowerShell
lzc completion powershell | Out-String | Invoke-Expression
```

## Verification

Run Go tests:

```bash
go test ./...
```

## Contributing

Contributions of code, documentation, bug reports, tests, and ideas are welcome. Please read [CONTRIBUTING.md](./CONTRIBUTING.md) before opening a pull request.

## Code of Conduct

All participants are expected to follow [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md).

## Acknowledgements

LazyCanvas is built on top of great open-source projects:

- [Wails v3](https://wails.io/) - desktop application framework
- [Svelte](https://svelte.dev/) - frontend UI framework
- [Cobra](https://cobra.dev/) & [huh](https://github.com/charmbracelet/huh) - CLI framework and interactive terminal prompts
- [excelize](https://xuri.me/excelize/) - Excel workbook generation
- [@icons-d2/svelte](https://github.com/godwin159/icons-d2) - UI icons

## License

LazyCanvas is licensed under the **GNU General Public License v3.0 (GPL-3.0)**.
