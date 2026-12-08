# Repository Guidelines

Mailrail is a cross-platform terminal email client built in Go with Bubble Tea. Work from the repository root and use the Go version declared in `go.mod`.

## Project Structure

- `main.go` starts the application. `cli/` contains command handlers, `app/` coordinates application state, and `tui/` owns terminal views. `view/` renders message content.
- `backend/`, `fetcher/`, and `sender/` handle mail operations. `daemon/`, `daemonclient/`, and `daemonrpc/` handle background work. `config/` owns settings and account configuration.
- Unit tests sit beside Go source files. Tagged integration tests live in `tests/integration/`. Bundled plugins live in `plugins/`, localized strings in `i18n/locales/`, and documentation and website assets in `docs/`, `public/`, and `assets/`.

## Build, Test, and Development Commands

| Command | Purpose |
| --- | --- |
| `make build` | Build `bin/mailrail`. |
| `make run` | Launch the terminal client from source. |
| `make test` | Run the default Go test suite. |
| `make lint` | Format Go code and run `go vet`. |
| `make test-coverage` | Generate `coverage.out` and `coverage.html`. |
| `npm --prefix docs ci`, then `npm --prefix docs run build` | Install locked dependencies and build the VitePress docs. |

## Coding Style and Testing

Use `gofmt` for Go indentation and formatting. Follow Go naming conventions and the surrounding package's patterns. Keep terminal presentation in `tui/`, provider behavior in `backend/`, and user-facing translations in the locale files. CI runs `golangci-lint` and builds on Linux, macOS, and Windows.

Use Go's `testing` package and name tests `Test<Behavior>` in `*_test.go`. Use `go test ./tui -run TestSnapshot` for focused snapshots. Add `-update` only for intentional output changes, then rerun without it. Run `go test -tags=integration ./tests/integration/...` with GreenMail configured as in [CI](.github/workflows/integration.yml). Keep secrets and real mailbox data out of tests and commits.

## Commits and Pull Requests

Use short Conventional Commit subjects such as `fix(imap): handle connection timeout`. Keep each PR focused on one logical change. Follow the [PR template](.github/pull_request_template.md), explain what changed and why, link related issues when applicable, and report the checks you ran. Include a screenshot or recording when terminal layout changes.
