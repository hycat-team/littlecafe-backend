# Backend Agent Guide

> Read once per session if the host has not already injected this file. Do not
> re-read it for every task; re-read only if it changed.

## 1. Startup

- Skills are workflows: `speckit-orchestrate` for a whole feature, the matching
  `speckit-*` for one step. Canonical: `.agents/skills/<name>/SKILL.md`; do not
  duplicate them under `.opencode/skills`. `.opencode/agents/*.md` is only a
  permission adapter.
- **Branch preflight (mandatory)**: before any file mutation - write/edit,
  codegen, format, migration, config/env/deploy change, dependency install, or
  Git staging - check the current branch. `main`, `master`, `trunk`, and
  detached HEAD are protected: STOP, ask the developer, and wait for approval.
  `develop` remains protected, but small chores defined in
  `docs/development/git-workflow.md` §0 have the developer's standing approval
  for direct commits; all other changes on `develop` stop and ask. Read-only
  work is allowed. Never create, switch, or stash a branch without permission.
- **Spec Kit overlays**: managed `.agents/skills/**` and managed
  `.specify/templates/*-template.md` MUST remain upstream. Before any managed
  `speckit-*` skill, read `docs/development/speckit-overrides/README.md`,
  `feature-binding.md`, and the matching delta. Only `speckit-orchestrate` and
  `speckit-worker` are repo-owned custom skills.
- Before Spec Kit: read `docs/development/spec-kit-workflow.md` and
  `docs/development/gates.md`. Before branch/PR/release work, read
  `docs/development/git-workflow.md`.
- Before feature files: `pwsh scripts/speckit/team-feature.ps1 resolve -Json`.
- Before local setup: `docs/development/bootstrap.md`.
- Before code: read the relevant `docs/system-design/` and `docs/development/`
  docs. Before config/secrets/env/deploy: read
  `docs/development/environments.md`.
- Only run Spec Kit when the user invokes it; not for small changes. Small tasks
  still follow the invariants and gate below.

## 2. Sources

- Requirements/ADRs: `littlecafe-docs`; baseline: `littlecafe-docs/project/register-baseline.md`; contracts: `contracts/`.
- Environment/release policy: `littlecafe-docs/deployment/environments.md`.
- Conflict priority: Constitution > littlecafe-docs > contracts > specs > source.
- Source/tests are evidence; stop and report conflicts. Do not copy PII or machine-local paths.

## 3. Invariants

- **Constitution**: `.specify/memory/constitution.md` is supreme for every task.
- **Boundaries**: no cross-service import or DB access. Reads via gRPC;
  mutations via events + transactional outbox.
- **Contracts first**: OpenAPI/Gin `oapi-codegen`, AsyncAPI/JSON Schema, protobuf
  for reads. Generated code committed; CI checks drift.
- **Shared code**: `shared/` is cross-cutting only; service-owned adapters and
  config live in the service. `configs/base.yaml` shared, `configs/<service>.yaml`
  owned.
- **Team**: 1 feature = 1 owner = 1 branch. `specs/<owner>-<NNN>-<slug>` on
  `feat/<slug>`; numbers per owner, slugs global. No `create-new-feature.ps1`, no
  `specs/registry.md`, no other feature's `specs/**`, and no shared file without
  `plan.md`. `.agents/skills/**`, `.specify/**`, `scripts/speckit/**` change only
  through a `chore/*` PR; feature branches must not edit them.
- **Migrations**: one open feature per service; rebase `main`; never edit applied
  migrations; run on an empty DB and stay idempotent. Filenames use
  `YYYYMMDDHHMMSS_<slug>.sql`; create them with `make migrate-create` (never
  sequential numbers or `-s`).
- **Frontend handoff**: update `specs/<owner>-<NNN>-<slug>/frontend-guide.md` on
  client-surface changes; set `READY_FOR_FRONTEND` only when contract, code,
  tests, and counted sync are complete.
- **Backend integration handoff**: update
  `specs/<owner>-<NNN>-<slug>/backend-integration-guide.md` on gRPC/event or
  other service-to-service surface changes; set `READY_FOR_BACKEND` only when
  contract, code, tests, and counted sync are complete. Record a no-change
  conclusion in `tasks.md` when the surface is unchanged.
- **Secrets**: only SOPS ciphertext is committed; local/VPS plaintext `.env*`
  stays gitignored and mode 600.
- **Git**: no commit/push/tag/branch/reset/release unless requested; never
  write on `main`. On `develop`, write only for small chores defined in
  `docs/development/git-workflow.md` §0. `$speckit-orchestrate` gets one commit
  per gated phase + verified `fixup!`; workers never. Commit only on the task
  branch (`feat/<slug>`, `fix/<slug>`, `chore/<slug>`, or `hotfix/<slug>`) or
  directly on `develop` for a small chore; never commit
  `.specify/owner.json`, `.specify/feature.json`, or another feature's `specs/**`.
- **Promotion**: work stops at `develop`. Do not push, merge, or fast-forward
  `main`, and do not create tags, unless the developer explicitly requests a
  promotion/release. Promote only after `origin/develop` CI is green; use a
  fast-forward from `develop`.
- **Managed skills/templates**: never hand-edit managed `.agents/skills/**`
  (`speckit-orchestrate` and `speckit-worker` are repo-owned exceptions) or
  managed `.specify/templates/*-template.md`. Team deltas live in
  `docs/development/speckit-overrides/`; template additions use
  `.specify/templates/overrides/` (or a repo-owned template).
- **Language**: i18n via `shared/pkg/i18n`; identifiers/logs English; specs and
  reports Vietnamese; `.env*` comments English.
- **Docs**: one topic = one canonical file; link instead of duplicating. Policy
  lives in `littlecafe-docs`, implementation here; runbooks are local-only and
  live outside the repositories. See `docs/README.md` §Quy tắc tài liệu.
- **Paths**: relative only.

## 4. Gate

- Read `docs/development/gates.md` before running a gate; it is the single source
  of truth.
- `make check` includes `generate-check`, workspace `test-race`, and
  `team-check`; never run it inside a task/phase loop. Inside a phase, run scoped
  `go test -race` only.
- If a gate step does not apply, say so; a silent skip reads as a pass.

## 5. Task routing

| Task | Read first |
| --- | --- |
| Spec Kit feature | `docs/development/spec-kit-workflow.md`, `docs/development/speckit-overrides/README.md`, matching skill |
| Git / PR / release | `docs/development/git-workflow.md` |
| Architecture / boundaries | `docs/system-design/architecture.md` |
| API / events / gRPC | `contracts/`, `docs/system-design/design-pattern.md`, `docs/system-design/event-driven-design.md` |
| Data / migrations | `docs/system-design/data-and-migrations.md`, `docs/development/spec-kit-workflow.md` |
| Config / env / deploy | `docs/development/environments.md`, `docs/development/sops-keys.md`, `docs/operations/deployment.md` |
| Security / runtime / AI | `docs/system-design/security.md`, `docs/system-design/runtime-observability.md`, `docs/system-design/ai-service.md` |
| Frontend handoff | `docs/development/spec-kit-workflow.md`, `.specify/templates/frontend-guide-template.md` |
| Backend integration handoff | `docs/development/spec-kit-workflow.md`, `.specify/templates/backend-integration-guide-template.md` |

## 6. Behavior

- Use the `question` tool for developer decisions, with consequences and
  "(Recommended)"; prose only for open-ended questions.
- **Branch question** before any mutation on a protected branch, except a small
  chore on `develop` (commit directly, per `git-workflow.md` §0). For other
  changes, offer concrete choices, for example:
  1. Create `feat/<slug>` from `develop` (Recommended for a feature)
  2. Create `fix/<slug>` from `develop` (bug fix)
  3. Create `chore/<slug>` from `develop` (docs/config/CI/tooling)
  4. Create `hotfix/<slug>` from `main` (production incident)
  5. Stop; stay read-only
  If the working tree is dirty, add the choices: create from current HEAD,
  stash → switch `develop` → create → pop, or stop.
- Propose and take the next step; stop only at documented stop conditions.
- Write tests with the change; run codegen; prefer Makefile targets.
- Do not create entities, routes, RPCs, events, fixtures, or sample data to
  illustrate.
