# Agent notes

## Project structure
- `main.go` is the Wails desktop entrypoint: it registers `internal/services` and embeds `frontend/dist`.
- `cli/main.go` starts the Cobra CLI in `cli/cmd`; the CLI and desktop app share core packages under `internal/`.
- Svelte/Vite source lives in `frontend/src`. `frontend/bindings/` is generated from Go services by Wails; do not edit generated bindings by hand.

## Commands
- Run the desktop app with `wails3 dev`.
- Run Go tests with `go test ./...`; focus the cache tests with `go test ./internal/cache`.
- Frontend checks/builds: from `frontend/`, run `pnpm run check` or `pnpm run build`. Install the locked dependencies with `pnpm install --frozen-lockfile`.
- Build the CLI alone with `go build -o ./bin/lzc ./cli`.
- Build both artifacts with `make build`. It intentionally builds CLI then GUI serially: the Wails task can run `go mod tidy`, so do not run the two build phases concurrently.

## Generated files and verification
- Wails frontend/build tasks regenerate `frontend/bindings/` and `frontend/dist/`; `frontend/dist/` is embedded by `main.go`. Change Go service APIs or frontend source, not generated output.
- The release workflow builds artifacts but does not run tests. Run `go test ./...` and `cd frontend && pnpm run check` for focused verification.
