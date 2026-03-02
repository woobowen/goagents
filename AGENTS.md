# Repository Guidelines

## Project Structure & Module Organization
- Root module is `llm4edu/goagents` (Go `1.25.6`).
- Entry point: `cmd/goagents/main.go`.
- Core packages:
  - `internal/api`: HTTP routes, SSE handlers, request validation, localized messages.
  - `internal/llm`: OpenAI-compatible client, prompts, structured-output schemas.
  - `internal/studyplan`: domain types and service abstraction.
  - `internal/config`: config loading via Viper.
- Runtime/config artifacts:
  - `config.yaml`: default local config.
  - `Dockerfile`: multi-stage container build.
  - `docs/api.md`: endpoint contracts and curl examples.

## Build, Test, and Development Commands
- `go run ./cmd/goagents` starts the API server (default port from `config.yaml`).
- `go build ./...` builds all packages.
- `go test ./...` runs all tests.
- `go test -v ./...` runs tests with verbose output.
- `go vet ./...` runs static checks.
- `gofmt -w <files>` or `go fmt ./...` formats code.
- If local environment blocks default Go cache, use: `GOCACHE=/tmp/go-build go test ./...`.

## Coding Style & Naming Conventions
- Always keep code `gofmt`-formatted.
- Follow Go naming conventions (`MixedCaps` exported symbols, short lowercase package names).
- Keep handlers/service methods focused and small; prefer explicit returned errors over panics.
- Reuse existing API error keys/messages (`internal/api/errors.go`, `internal/api/messages_zh_cn.go`) instead of introducing ad-hoc strings.
- For structured output, keep schema/prompt/type definitions aligned across:
  - `internal/llm/prompts.go`
  - `internal/llm/schemas.go`
  - `internal/studyplan/types.go`

## Testing Guidelines
- Use Go `testing` package.
- Test files must be named `*_test.go`; test funcs `TestXxx`.
- Prefer table-driven tests for parser/decoder/validation logic.
- When changing LLM decoding/schema behavior, add or update tests in `internal/llm/*_test.go`.

## Commit & Pull Request Guidelines
- Use concise imperative commit messages (e.g., `Add knowledge quiz endpoint`).
- PR description should include:
  - problem/context,
  - implementation notes,
  - verification commands run (build/test/curl),
  - API/doc updates if contracts changed.
- Keep changes scoped; avoid unrelated refactors in the same PR.

## Security & Configuration Tips
- Never commit real API keys or secrets.
- `OPENAI_API_KEY` is required at runtime.
- Config file path can be overridden by `CONFIG_PATH`; otherwise `./config.yaml` is used.
- For container deployment, ensure env/config values are injected externally (K8s secret, CI/CD vars, etc.).
