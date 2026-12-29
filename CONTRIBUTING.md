# Contributing to LazyCanvas

Thank you for your interest in improving LazyCanvas. Contributions of code, documentation, bug reports, tests, and ideas are welcome.

## Development Setup

LazyCanvas uses Go for the CLI and shared services, Wails v3 for the desktop application, and Svelte/Vite for the frontend.

Requirements:

- Go
- Node.js and pnpm
- Wails v3 CLI

Install the frontend dependencies:

```bash
cd frontend
pnpm install --frozen-lockfile
```

## Running the Project

Build the CLI:

```bash
go build -o ./bin/lzc ./cli
```

Run the desktop application in development mode:

```bash
wails3 dev
```

## Making Changes

1. Search existing issues and pull requests before starting work.
2. Create a focused branch for each change.
3. Keep changes small and consistent with the existing project structure.
4. Add or update tests when changing behavior.
5. Update documentation when changing setup, commands, configuration, or user-visible behavior.
6. Do not edit generated frontend bindings or `frontend/dist` manually. Wails build tasks generate those files.

LazyCanvas has a shared architecture:

- `cli/` contains Cobra CLI commands.
- `internal/` contains shared services and application logic.
- `main.go` is the Wails desktop entry point.
- `frontend/src/` contains Svelte source code.
- `frontend/bindings/` contains generated Wails bindings.

## Verification

Run the relevant Go tests:

```bash
go test ./...
```

The cache package can be tested separately:

```bash
go test ./internal/cache
```

Check the frontend:

```bash
cd frontend
pnpm run check
pnpm run build
```

Run the complete build only after relevant checks pass:

```bash
make build
```

The release build intentionally builds the CLI and desktop application serially. Do not run the CLI and Wails build phases concurrently.

## Pull Requests

Before submitting a pull request:

- Explain the problem and the chosen solution.
- Link related issues when applicable.
- Describe how the change was tested.
- Include screenshots or short recordings for significant UI changes.
- Ensure new or changed behavior is covered by tests where practical.
- Confirm that formatting and checks pass.

Keep pull request titles concise and descriptive. Reviewers may request changes or ask for a focused scope before merging.

## Reporting Bugs

Use GitHub Issues and include:

- A clear description of the problem.
- Steps to reproduce it.
- Expected and actual behavior.
- Operating system and relevant software versions.
- Logs or screenshots when they help diagnose the issue.
- Information for reporting security-sensitive vulnerabilities through a private channel rather than a public issue.

## Code Style

- Use `gofmt` for Go files.
- Follow existing naming and package conventions.
- Keep functions focused and avoid unrelated refactors.
- Prefer clear user-facing errors and actionable messages.
- Write comments only when they explain intent or behavior that is not apparent from the code.

## Community Standards

All participants are expected to follow `CODE_OF_CONDUCT.md`. Please report conduct concerns privately through the repository's maintainer or security contact channels.

## License

By contributing, you agree that your contributions will be licensed under the GNU General Public License v3.0, the license used by this project.
