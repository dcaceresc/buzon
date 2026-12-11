# Repository Guidelines

Buzón is a cross-platform terminal email client built in Go with Bubble Tea. Work from the repository root and use the Go version declared in `go.mod`.

## Project Structure

- `main.go` starts the application. `cli/` contains command handlers, `app/` coordinates application state, and `tui/` owns terminal views. `view/` renders message content.
- `backend/`, `fetcher/`, and `sender/` handle mail operations. `daemon/`, `daemonclient/`, and `daemonrpc/` handle background work. `config/` owns settings and account configuration.
- Unit tests sit beside Go source files. Tagged integration tests live in `tests/integration/`. Bundled plugins live in `plugins/`, localized strings in `i18n/locales/`, and documentation and artwork in `docs/` and `assets/`.

## Build, Test, and Development Commands

| Command | Purpose |
| --- | --- |
| `make build` | Build `bin/buzon`. |
| `make run` | Launch the terminal client from source. |
| `make test` | Run the default Go test suite. |
| `make lint` | Format Go code and run `go vet`. |
| `make test-coverage` | Generate `coverage.out` and `coverage.html`. |

## Coding Style and Testing

Use `gofmt` for Go indentation and formatting. Follow Go naming conventions and the surrounding package's patterns. Keep terminal presentation in `tui/`, provider behavior in `backend/`, and user-facing translations in the locale files. GitHub Releases publishes builds for Linux, macOS, and Windows.

Use Go's `testing` package and name tests `Test<Behavior>` in `*_test.go`. Use `go test ./tui -run TestSnapshot` for focused snapshots. Add `-update` only for intentional output changes, then rerun without it. Run `go test -tags=integration ./tests/integration/...` with GreenMail configured using [Docker Compose](tests/integration/docker-compose.yml). Keep secrets and real mailbox data out of tests and commits.

## Commits and Pull Requests

Escribe el título y el cuerpo de los commits y las PR en español. Usa Conventional Commits con el tipo y el alcance en inglés y un verbo en infinitivo en el título, por ejemplo `fix(imap): manejar el tiempo de espera de conexión`. Separa el título del cuerpo con una línea en blanco y explica qué cambió y por qué. Al introducir una incompatibilidad, usa `!` en el título y un pie `BREAKING CHANGE:` en español.

Mantén cada commit y PR centrados en un cambio. Incluye las pruebas y la documentación de la funcionalidad en su mismo commit. Usa la [plantilla de PR](.github/pull_request_template.md), enlaza los issues relacionados cuando corresponda e informa qué pruebas ejecutaste. Incluye una captura o un video cuando cambie la interfaz de terminal.

## Versionado y publicación

Declara la versión de cada lanzamiento en [VERSION](VERSION) con el formato `0.N.M`. Aumenta el parche para correcciones o cambios pequeños. Aumenta la versión menor y reinicia el parche para funcionalidades importantes. Los cambios exclusivamente de configuración no requieren incrementar la versión.

Cuando `VERSION` aumenta en `master`, el flujo de publicación etiqueta el commit integrado como `v0.N.M` y publica los binarios y sus sumas SHA-256 con GoReleaser. Conserva las etiquetas publicadas en sus commits originales. Las PR y las ejecuciones manuales sirven para verificar la compilación. Si una publicación falla, vuelve a ejecutar el flujo del commit integrado.

Los binarios publicados muestran su versión con `buzon --version`. `buzon update` instala la última versión estable de GitHub Releases para el sistema y la arquitectura del usuario.
