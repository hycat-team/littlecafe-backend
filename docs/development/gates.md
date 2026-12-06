# Gates

Single source of truth for gates. Do not restate gate commands in other documents or skills.

| Change | Gate |
| --- | --- |
| Small fix (typo, docs, config, single task) | `make lint` + `go test` for packages touched; add `make team-check` when `specs/**`, `.specify/**` or `scripts/speckit/**` changed |
| One phase of a feature | `gofmt -l` on the files changed by that phase + `go vet` on the packages touched by that phase + `go test -race -count=3` scoped to the packages touched + `make team-check` |
| Before push/tag/close-out | `make check` (includes `team-check`); plus boundary/contract/Compose checks from `.github/workflows/ci.yml` when scope changes |

- `make check` includes `generate-check`, workspace `test-race`, and `team-check`; never run it inside a task or phase loop.
- PR CI runs unit tests, layer coverage, diff coverage on PRs, and vet; the race detector runs on push to `develop`. Integration tests are gated by `TEST_DATABASE_DSN` and do not run in PR CI.
- The drift gate covers generated sources (`contracts/`, `services/*/internal/di`) and `go.work.sum`; regenerate both with `make generate`.
- `make check` runs `coverage-test` and `coverage-check`: business statement coverage must stay at or above `COVER_MIN` (default `80`), and each layer must meet `scripts/coverage/layers.txt`. Current gates are domain `90`, application `80`, usecase `80`, shared `pkg` `85`, presentation/delivery `70`, and service adapters `65`; application/usecase actual coverage should stay near `85` to leave headroom above the gate. PRs also run diff coverage (`80%` for application/domain/shared pkg, `70%` presentation/delivery, `65%` adapters) against the base SHA via `make coverage-check DIFF_BASE=<ref>`.
- `make coverage-report` writes `coverage/coverage.business.out`, `coverage/coverage.data-access.out` and `coverage/summary.md` without failing; `coverage-check` enforces the gates. Data access (`services/*/infrastructure/persistence` and `shared/infrastructure/{db,repositories,messaging,caching,audit}`) is reported separately but is not gated until a DB-backed integration job runs in CI. Excluded/generated/wiring counts are printed with the report; adjust `COVER_EXCLUDE` or `layers.txt` when the boundary changes.
- Inside a phase, run scoped `go test -race` only; never run `make test-race`.
- `make lint` (`fmt-check` + workspace `vet`) and `make test-race` are workspace-wide; run them only at close-out, not in a per-phase loop.
- If a gate step does not apply, say so in the report; a silent skip reads as a pass.
