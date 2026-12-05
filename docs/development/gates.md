# Gates

Single source of truth for gates. Do not restate gate commands in other documents or skills.

| Change | Gate |
| --- | --- |
| Small fix (typo, docs, config, single task) | `make lint` + `go test` for packages touched; add `make team-check` when `specs/**`, `.specify/**` or `scripts/speckit/**` changed |
| One phase of a feature | `gofmt -l` on the files changed by that phase + `go vet` on the packages touched by that phase + `go test -race -count=3` scoped to the packages touched + `make team-check` |
| Before push/tag/close-out | `make check` (includes `team-check`); plus boundary/contract/Compose checks from `.github/workflows/ci.yml` when scope changes |

- `make check` includes `generate-check`, workspace `test-race`, and `team-check`; never run it inside a task or phase loop.
- PR CI runs unit tests, coverage, and vet only; the race detector runs on push to `develop`/`main`. Integration tests (when added) use a separate build tag and do not run in PR CI.
- The drift gate covers generated sources (`contracts/`, `services/*/internal/di`) and `go.work.sum`; regenerate both with `make generate`.
- `make check` also runs `coverage-check`: business-code statement coverage must stay at or above `COVER_MIN` (default `80`). The scope excludes `cmd/`, `internal/di/`, `internal/bootstrap/`, `database/migrations/`, generated files, `contracts/openapi/`, `infrastructure/persistence/` (service-owned persistence adapters covered by DSN-gated integration tests), and `shared/infrastructure/`; adjust `COVER_EXCLUDE` in the Makefile when the boundary changes.
- The service persistence exclusion is temporary: PR CI does not run integration tests, so the coverage calculation will be revised separately (DB-backed coverage job or diff coverage).
- Inside a phase, run scoped `go test -race` only; never run `make test-race`.
- `make lint` (`fmt-check` + workspace `vet`) and `make test-race` are workspace-wide; run them only at close-out, not in a per-phase loop.
- If a gate step does not apply, say so in the report; a silent skip reads as a pass.
