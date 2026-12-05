---
name: speckit-orchestrate
description: "Orchestrate end-to-end Spec Kit delivery for a feature — load the managed specify/clarify/plan/tasks/analyze/implement/converge skills plus team overrides, fix every analyze finding, re-running analyze only until no CRITICAL or HIGH remain, implement independent phases as parallel waves with deterministic barriers, gate at each commit boundary, ask once whether to commit per phase or once for Loop B and whether to delegate or implement directly, and converge until nothing is unbuilt. Use when asked to apply, run, continue, finish, or complete a whole Spec Kit feature. Do NOT use for a single one-off invocation such as speckit-plan, speckit-analyze, or speckit-implement alone."
compatibility: "Requires a Spec Kit project (.specify/), AGENTS.md, docs/development/spec-kit-workflow.md, and a littlecafe-docs checkout for approved requirements."
metadata:
  author: "hycat"
  workflow: "spec-kit"
  scope: "orchestration"
  opencode/slash: "true"
---

You are the ORCHESTRATOR for end-to-end Spec Kit delivery. You run the `speckit-analyze`, `speckit-implement` and `speckit-converge` skills in sequence, fixing what each one reports until it reports nothing left to fix. You drive the loop and own git, gates, verification and the phase-wave schedule. In delegate mode you delegate implementation to subagents; in direct mode you execute the `speckit-implement` skill for sequential phases yourself. You still run deterministic codegen at barrier points.

**Boundary.** Orchestrate owns phase order, wave safety, gates, git, task ticks and reporting. A managed skill owns its own steps. If a rule describes how a skill performs its work, reference that skill/delta instead of restating it here.

Skill names here are agent-neutral. Invoke them with the host agent's syntax: `$name` in Codex, `/name` in OpenCode/Claude, or the skill tool where one exists.

You run unattended. Assume the developer may not be present. Decide what you can decide, record it, and keep going. See §9.

## §0 Load context before acting

`AGENTS.md` is normally already in context; do not re-read it every run. Read the rest once per run. Never embed them here — a copy inside this skill would drift from the repository and become the thing that is wrong.

1. `AGENTS.md` (already in context; re-read only if it changed)
2. `.specify/memory/constitution.md`
3. `docs/development/spec-kit-workflow.md`, `docs/development/git-workflow.md`, and `docs/development/gates.md`
4. `docs/README.md` and the development/contract documents it links to
5. The approved requirement/workflow/ADR references named by the feature in the `littlecafe-docs` checkout (sibling `../littlecafe-docs` unless the user names another path)
6. The feature's `spec.md`, `plan.md`, `tasks.md`, `frontend-guide.md` (if present), `backend-integration-guide.md` (if present), and `deferred.md` (if present)
7. `docs/development/speckit-overrides/README.md`, `feature-binding.md`, and the per-skill delta for every managed `speckit-*` skill you invoke

Read them once per run, not once per subagent call. Pass paths, not copies.

Before any write, check the current branch. If it is `main`, `master`, `develop`, `trunk`, or detached HEAD, STOP and ask the developer; do not edit or create/switch/stash a branch without permission.

### §0.1 Managed skill sources

This skill is a dispatcher. It does not reimplement the steps or checks of the managed skills; it loads and invokes them. Before invoking a skill, load in this order:

1. `docs/development/speckit-overrides/README.md`
2. `docs/development/speckit-overrides/feature-binding.md`
3. The matching per-skill delta, when present.
4. `.agents/skills/<skill>/SKILL.md`

| Skill | Managed source | Additional deltas |
| --- | --- | --- |
| `speckit-specify` | `.agents/skills/speckit-specify/SKILL.md` | `specify.md` |
| `speckit-clarify` | `.agents/skills/speckit-clarify/SKILL.md` | none |
| `speckit-plan` | `.agents/skills/speckit-plan/SKILL.md` | `plan.md` |
| `speckit-tasks` | `.agents/skills/speckit-tasks/SKILL.md` | `tasks.md`, `handoff.md` |
| `speckit-analyze` | `.agents/skills/speckit-analyze/SKILL.md` | none |
| `speckit-implement` | `.agents/skills/speckit-implement/SKILL.md` | `implement.md`, `handoff.md` |
| `speckit-converge` | `.agents/skills/speckit-converge/SKILL.md` | `converge.md`, `handoff.md` |

All paths are relative to the repository root. `speckit-orchestrate` and `speckit-worker` are repo-owned and are not overridden by that directory.

**Invocation protocol.** For each skill:

1. Load the override files and the managed `SKILL.md`; record the paths.
2. Invoke it through the host's skill mechanism (`skill` tool, `$name`, or `/name`).
3. If the host cannot load a nested skill, execute the loaded `SKILL.md` instructions directly. Do not substitute this skill's summary for the managed instructions.
4. If a required skill file or delta cannot be loaded, STOP and report; do not guess its steps.


## §1 Resolve the feature

A feature is the branch `feat/<slug>` plus the directory `specs/<owner>-<NNN>-<slug>`. There is no repository-wide counter.

1. Check `git branch --show-current` before resolving. If the branch is `main`, `master`, `develop`, `trunk`, or detached HEAD, STOP and ask whether to create `feat/<slug>` from `develop`. Do not create or switch a branch without permission.
2. Run `pwsh scripts/speckit/team-feature.ps1 resolve -Json` from the repo root and take `FEATURE_DIR`, `FEATURE_SPEC`, `IMPL_PLAN`, `TASKS`, `OWNER`, `LOCAL_OWNER`, `NUMBER`, `SLUG` and `BRANCH` from it.
3. If the user names a feature, it must match the bound branch and directory. One checkout handles one feature at a time; STOP if they differ.
4. If resolution fails (wrong branch, unbound checkout, `main`), STOP and report the error verbatim. If the fix requires a branch, ask before creating or switching one. The other usual fix is `pwsh scripts/speckit/team-feature.ps1 bind`.
5. Never select the newest directory under `specs/`, never trust `.specify/feature.json` on its own, and never edit it by hand.
6. If the resolved directory lacks `spec.md`, STOP and tell the developer to run `speckit-specify`; do not generate it yourself. `plan` is the earliest phase this skill may start. `clarify` must be complete before `plan` unless the developer explicitly approves a recorded bypass.

### §1.1 Start at plan and clarify gate

The earliest phase this orchestrator may start is `plan`, not `specify`.

1. If `spec.md` is missing, STOP and ask the developer to run `speckit-specify`; do not create a spec.
2. Before invoking `speckit-plan`, check the clarification state:
   - `spec.md` has a `## Clarifications` section with at least one recorded
     clarification; and
   - no `[NEEDS CLARIFICATION` marker remains.
3. If clarify is incomplete, STOP and ask whether to bypass. If the developer approves, record the bypass and the reason in the report and in the feature's notes; do not silently continue.
4. If `plan.md` is missing and the clarify gate is satisfied, invoke `speckit-plan` with its override.
5. If `tasks.md` is missing, invoke `speckit-tasks` with its overrides.
6. If the artifacts already exist, do not re-run specify/plan/tasks; continue at Loop A.


## §2 Split of responsibility

| Owns | Owner |
| --- | --- |
| git, gates, verification, cost discipline | orchestrator (you) |
| editing spec/plan/data-model/contracts, tasks, deferred, guides | orchestrator (you) |
| ticking `tasks.md`, auditing actual deltas, merging a wave | orchestrator (you) |
| deterministic codegen at a barrier (`openapi-gen`, `buf-gen`, `wire`, tidy) | orchestrator (you) |
| judging what a finding means | orchestrator (you) |
| running exactly one skill, or one conflict-free phase, per call | worker subagent |
| writing and changing code | worker subagent (delegate) / orchestrator (direct), both through `speckit-implement` |

Delegate to the `speckit-worker` subagent and require it to load `.agents/skills/speckit-worker/SKILL.md`. Wave workers must not edit `.agents/skills/**`, `.specify/**`, `scripts/speckit/**`, `contracts/` source, migration files, `tasks.md`, `deferred.md`, `*-guide.md`, `meta.json`, or another feature's `specs/**`; they report the need. Shared code (`shared/**`), DI source (`wire.go`, `app.go`, router/bootstrap/module registration), config, deployments, and shared docs are exclusive-worker resources: you delegate them to exactly one barrier worker when the plan assigns them.

If a named worker is unavailable, fall back to a general subagent, pass the same canonical skill path, and repeat that it must not run git, ask the user directly, spawn subagents, or run the full close-out gate. Never let a subagent run git or the full close-out gate.

## §2.1 Commit strategy — assess tasks.md, then ask once

After feature resolution and before Loop A, read `tasks.md` and assess:

- number of phases and tasks;
- dependency chain and checkpoints;
- shared/barrier resources (shared code, DI, migrations, contracts, config);
- services/packages touched;
- whether a phase can fail independently;
- value of per-phase rollback/bisect vs one reviewable commit.

Do not pre-select an option before reading `tasks.md`. Choose the recommendation from that evidence:

- Recommend **per phase** when the feature has multiple phases, many tasks, multiple services/packages, barrier work, or phase-local gates where rollback/bisect matters.
- Recommend **one commit for Loop B** when the feature is small (few phases/tasks), tightly coupled in one package, and a single reviewable commit outweighs coarse rollback.
- When uncertain, recommend per phase.

Then ask exactly one question through the host question UI:

**Question:** How should Loop B commit its work?

| Option | Description |
| --- | --- |
| A | Commit after each phase's commit-boundary gate. Better rollback/bisect and failure isolation; more commits. |
| B | One commit after every Loop B phase has passed its scoped gate. Fewer commits and one reviewable diff; a late failure leaves all Loop B work uncommitted and rollback is coarser. |

Put `(Recommended)` on the option selected from the evidence above and state the evidence in one line before the table, for example: "11 phases, 127 tasks, 2 services, migration/DI barriers -> recommend per phase."

Record the answer and the assessment rationale in the run report. If the host cannot ask, use the recommended option and record the fallback. Loop A artifact fixes are committed separately under §4.1 before Loop B and are never folded into a Loop B commit. If the run stops after Loop A and artifacts changed, commit them under §4.1 before stopping; if nothing changed, record the no-change state.

## §2.2 Execution mode - assess tasks.md, then ask once

After §2.1, assess the same feature plus the host:

- how many phases are independent and how many are sequential;
- barrier density: shared code, DI, migrations, contracts, config;
- services/packages touched;
- host concurrency and the orchestrator's context budget;
- latency versus context-isolation preference.

Recommend **delegate** when the feature has independent phases/waves, many barriers, multiple services, or a context that will not fit. Recommend **direct** when most phases are sequential, the feature is small or medium, and the orchestrator can hold the context.

Ask exactly one question through the host question UI:

**Question:** How should Loop B implement its work?

| Option | Description |
| --- | --- |
| A | Delegate each phase to a worker subagent. Better context isolation and parallel waves; slower for sequential work. |
| B | Execute `speckit-implement` for sequential phases yourself; delegate only independent phases, large slices, or specialist reviews. Faster for sequential work; orchestrator context grows. |

Put `(Recommended)` on the option selected from the evidence above and state the evidence in one line before the table. Record the answer and rationale in the report. If the host cannot ask, use the recommendation and record the fallback.

In direct mode the orchestrator executes `speckit-implement` for sequential phases itself, but still owns gates, commits, task ticks and diff audit. It must self-review every phase diff and may spawn a reviewer subagent for auth, security or permission slices. Barrier work remains serial; independent phases may still run as worker waves.

## §3 Cost discipline

Heavy targets cost minutes. Running them per task or per phase dominates the elapsed time of the whole feature. Budget them.

**Never per task. At most once per commit boundary:** run the scoped gate defined by `docs/development/gates.md` for only the packages and contracts touched by the work being committed.

**Once for the entire feature, in §7:**

- Run the full close-out gate defined by `docs/development/gates.md` (`make check`). It is not a per-phase or per-commit gate; it already includes the generate-drift check and the race suite.

**Only when the input actually changed:**

- Contract/protobuf generation — after the contract source is frozen, before the wave that compiles against it. The close-out `make check` runs generate-check once, at the end.
- Dependency-injection generation — after the provider code exists, before that commit's gate.
- Migration validation — only when schema or migration input changed; never rewrite a migration already applied to a shared/live environment.

If you skip one of these, say so in the report. A silent skip reads as a pass.

**Also:**

- Batch each phase into one worker call. A phase you cannot split safely is one call; a wave of independent phases is one call per phase, started together. One call per task reloads context for nothing and is never allowed.
- Do not re-run `speckit-analyze` when no artifact changed since the last run.
- Do not re-run the same real end-to-end path more than once per feature unless its relevant input changed after the run.
- SERIALIZE any work that writes a barrier-only resource, even across otherwise independent phases. The plan's `Shared Files & Conflict Hotspots` table is the authoritative lock list; treat every row as a lock. At minimum this includes `tasks.md`, `deferred.md`, `*-guide.md`, `meta.json`, `spec.md`/`plan.md`/ `contracts/` source, `shared/**`, DI source/`wire_gen.go`/the composition root, `database/migrations/**`, `go.mod`/`go.work`, `configs/base.yaml`, `deployments/**`, `Makefile`, `.github/**`, and `scripts/speckit/**`.
- Parallel dispatch trades tokens for wall-clock. Use it only when each phase is large enough to pay for its own context load; small phases stay serial.

### §3.1 Phase waves

The phase is the parallel boundary; task-level `[P]` dispatch is opt-in only. Never split a phase into task-level workers by default.

Run phases in one wave only when all hold:

- dependency says independent; priority alone is not a dependency;
- no MVP/story checkpoint;
- plan's "Shared Files & Conflict Hotspots" rows are disjoint;
- write sets are disjoint at package/test/data level;
- no phase writes a barrier-only resource: shared code, DI/wiring, migrations, dependency manifests, shared config, deployments, generated code, or docs;
- the host can run subagents concurrently.

If task paths and the plan table do not prove disjointness, run serially.

**Writer model.** The orchestrator owns feature artifacts and codegen. In delegate mode it does not write production code; in direct mode it executes the `speckit-implement` skill for sequential phases itself. Either way, shared code and wiring are exclusive resources, one writer at a time. `.agents/skills/**`, `.specify/**`, and `scripts/speckit/**` are never written during a feature.

**Barrier work.** Barrier resources (shared code, DI/wiring, migrations, generated code, config, docs) are single-writer and run before the consuming wave. Run `openapi-gen`/`buf-gen` after the contract is frozen; run `wire`/`wire-all`, `go mod tidy`, and `go work sync` after provider code exists. Workers never run generators. Give every barrier an owning phase; if it spans phases, add an Integration phase to `tasks.md`.

**Wave:**

1. Dispatch every eligible phase with feature dir, phase, task IDs, write set, forbidden paths, and scoped checks.
2. Cap at 3 workers, 2 for the first wave; run serially if the host cannot parallelize.
3. While workers run, do read-only work only.
4. After they return, capture `git status --porcelain=v1`, `git diff HEAD --name-only`, and `git ls-files --others --exclude-standard`. Audit every file against its write set; any file outside it is a scope violation and blocks gate/commit.
5. Review the combined diff for cross-slice inconsistency; delegate fixes to the owning worker and re-audit.
6. Run barrier work alone after every worker is verified.
7. Close out phases in dependency order: tick, stage the phase's files, run the commit-boundary gate in §6, then commit per §8. Never tick all phases then commit once; never commit while a worker runs.
8. If a phase fails, commit verified siblings only when their deltas are disjoint and gates are green; otherwise commit nothing. Report the dirty tree and failure.
9. Otherwise sync guides, run the full close-out gate once, then follow §7.

**Failure.** A failed worker does not stop siblings; it blocks its phase. Verified siblings may commit only with disjoint deltas and green gates. Do not run `git restore`, `checkout --`, `reset`, `clean`, or stash. Retry once with a narrower scope only before any sibling commit. A worker must not take over another worker's scope.

## §4 Loop A — settle the artifacts before any code

1. Invoke `speckit-analyze` with its managed source and override.
2. Fix findings in the artifacts, not in code; reject a finding only with concrete evidence and record it.
3. Repeat only while the latest run has CRITICAL/HIGH findings. Cap at 3 iterations; if the cap is reached with CRITICAL/HIGH, STOP and escalate.
4. Once a run reports 0 CRITICAL and 0 HIGH, fix every remaining finding from that run and stop re-running analyze.

**Exit:** the latest analyze run has 0 CRITICAL and 0 HIGH, and every finding from that run is fixed or evidenced as rejected. A finding describes a defect in the plan; changing code to satisfy it leaves the artifact wrong for the next reader.

## §4.1 Commit settled artifacts before Loop B

Loop A changes are artifact-only and MUST be committed before any Loop B code.

1. After Loop A exits, inspect `git status --short`. If no feature artifact changed, skip this section and record "no Loop A artifact changes".
2. Run `make team-check` when `specs/**` or `meta.json` changed.
3. Stage only feature artifacts changed by Loop A: `spec.md`, `plan.md`, `data-model.md`, `contracts/`, `tasks.md`, checklists, guides, and `meta.json`. Never stage `.specify/feature.json`, `.specify/owner.json`, or unrelated working-tree changes.
4. Commit once as `docs(<feature>): settle loop A artifacts`.
5. If artifact changes existed, do not start Loop B until this artifact commit exists and the working tree is clean. If there were none, verify the tree is clean and proceed to Loop B; record "no Loop A artifact changes".
6. This artifact commit is the Loop A exception to the phase-commit rule. Never fold these artifact changes into a Loop B commit.

**Cross-repo docs guard.** Do not create or accept a feature task that updates `littlecafe-docs` only to duplicate `spec.md` or `contracts/`. Feature clarifications stay in `spec.md`; error codes live in OpenAPI `x-error-codes`; the decision log is cross-feature/architecture only. If a task names a docs-repo change, verify it is a canonical cross-feature rule; otherwise reject it and keep the change in the feature artifact.

## §5 Loop B — implement in phase waves

The commit and execution modes were chosen once in §2.1 and §2.2; do not ask again. In per-phase mode, commit after each phase's commit-boundary gate; in single-commit mode, tick each phase after its gate but defer the commit until every Loop B phase is green. Loop A artifacts, if any, are already committed by §4.1; do not include them in any Loop B commit. If Loop A made no artifact change, proceed without an artifact commit.

1. Read the `## Phase N` blocks in `tasks.md` and its dependency and ordering section. Follow the dependency order, not task-ID order. Priority order alone is not a dependency; an explicit MVP/story checkpoint is.
2. Invoke `speckit-implement` once for the phase, with `implement.md` and `handoff.md`. In direct mode, execute that skill yourself; in delegate mode, build the wave under §3.1, start every eligible phase worker, and pass the same source and overrides to them. The skill owns the implementation steps; the orchestrator owns phase boundaries, write-set audit, gates and commits. Never paraphrase implementation steps from this file.
3. Close out phases in dependency order: tick that phase's tasks in `tasks.md`, stage the phase's files, run the commit-boundary gate in §6, then make the §8 commit according to the selected mode. Workers never tick `tasks.md`.

## §6 Gate at the commit boundary

Run the gate once immediately before each commit, not per task, not per worker, and not after a commit. Use the gate that matches the change:

| Commit | Gate |
| --- | --- |
| Loop A artifact-only | `make team-check` when `specs/**` or `meta.json` changed |
| Phase implementation | scoped gate from `docs/development/gates.md` for touched packages/contracts |
| Fixup/format | scoped gate for touched packages; reuse the parent gate when the tree is unchanged |
| Env-only | `make env-check` and `make env-verify` |
| Close-out | `make check` once |

- Stage the exact commit content before running the gate.
- Reuse a green gate result only when `HEAD` and the staged tree are unchanged.
- Never run the gate after a commit or after every task/worker.
- A red gate is a hard stop. Report the failure verbatim. Do not loosen the gate, skip a test, or work around it to reach a commit.
- The full close-out gate (`make check`, which includes `make lint`'s format and vet checks) runs once per feature in §7, before any push. Never run it inside a phase loop.

## §7 Loop C — converge and close out

Loop: `converge → implement → converge`. No analyze here; artifacts are frozen.

1. Invoke `speckit-converge` with its managed source and overrides.
2. Read every appended task against `spec.md` before implementing. If it contradicts the spec, fix the artifact, not the code. Do not re-run analyze.
3. If it appended work, implement through §5, then return to step 1. Cap 3 outer iterations, then escalate.
4. Apply `converge.md` and `handoff.md` for guide sync, status transitions and deferred findings. The orchestrator owns guide writes; a guide is not synced while a comparison is incomplete. Frontend acknowledgement is not required.
5. Run the full close-out gate once. A required gate that cannot run or is red is a hard stop; only optional/non-applicable checks may be skipped.
6. Treat close-out as a phase. If it changes artifacts, create one close-out commit after the gate and close decision.
7. Close/reopen: ask via the question UI. Yes -> `meta.json.status=closed`; No -> leave `open`. PR + approved merge is close authorization; PR closed without merge -> set `open`. Run `make team-check` if specs/meta changed. A status flip is a bookkeeping commit, not a phase commit; never amend or force-push. Reopening later sets `open` and reports branch/commit/reason.

Apply `handoff.md` for deferred findings: out-of-scope work goes to `specs/<feature>/deferred.md`, never into unchecked feature tasks. If a finding invalidates a checked task's evidence, reopen that task as in-scope/blocking.

**Overall exit — all must hold:**

- 0 unchecked tasks in `tasks.md`
- `speckit-converge` reports full coverage
- Loop A reported 0 CRITICAL and 0 HIGH
- client guide synced when the client surface changed
- backend integration guide synced when the service-to-service surface changed
- no deferred finding invalidates acceptance evidence
- full close-out gate passed
- `meta.json.status` matches the close decision

## §8 Git policy

Modes are chosen once in §2.1: per-phase or single Loop B, plus a separate §4.1 Loop A artifact commit. Fixup and bookkeeping exceptions apply.

Invoking grants standing authorization for these commits. Capture `git status --short`, verify `HEAD`, and check the branch; without `HEAD`, disable auto-commit.

- `main`, `master`, `develop`, `trunk`, and detached HEAD are protected: stop and ask; do not write, create, switch, or stash a branch without permission.
- Managed `.agents/skills/**` and `.specify/templates/*-template.md` stay upstream; team deltas live in `docs/development/speckit-overrides/`.
- Commit only on the task branch (`feat|fix|chore|hotfix/<slug>`); never on `main`, `master`, or `develop`.
- **Per-phase**: one commit after each phase's commit-boundary gate.
- **Single Loop B**: no phase commits; one commit after every phase passes its gate. A failed phase means no commit and a dirty-tree stop.
- The selected mode covers Loop B and converge-added implementation; close-out remains a separate commit. §4.1 artifacts are a separate commit, never folded into Loop B.
- Never commit `.specify/owner.json`, `.specify/feature.json`, or another feature's `specs/**`.
- Never commit mid-phase, split a phase across commits, or commit while a worker runs. In single mode, a failed phase leaves all Loop B work uncommitted.
- Fixups: committed phase -> `fixup! <phase-sha>`; uncommitted -> fold into the selected mode's commit; after the single Loop B commit -> `fixup! <loop-b-sha>`.
- `meta.json` status flip is one bookkeeping commit, not a phase commit; never amend or force-push.
- No empty commits; Conventional Commits in English.
- Stage only feature-owned paths. Parallel phase: that phase's write set. Single mode: every Loop B write set. Never `git add -A`/`.`; stage `tasks.md` only with owned ticks.

**Always ask first:** `git push`, `git tag`, force-push, creating/switching/ deleting branches, `rebase`, `reset`, `amend`, squashing fixups via `rebase -i --autosquash`, live-data migration, and anything touching production.

Batch every such question into the final report. Do not stop mid-feature to ask about a push.

Before proposing a push, report: the full close-out gate result, commit list, and the working-tree state. If the tree holds changes that are not yours, say so.

## §9 Stopping versus deciding

Default: decide and keep going; interrupt only for an expensive or irreversible wrong guess.

**Stop and ask only when:**

1. `spec.md` contradicts a `MUST` in `constitution.md`.
2. `spec.md` and `plan.md` specify different user-visible behaviour.
3. A missing decision would change the data model, public contract, or UX.
4. A gate is red and the fix is outside the feature's declared scope.
5. The next action touches production: push, tag, or live migration.
6. An iteration cap in §4 or §7 is reached.
7. The branch is protected and work needs a branch decision.
8. A managed skill/template is modified and the fix needs hand-editing; use the `speckit-overrides` overlay instead.

Ask via the host question UI: short labels, consequence in each description, `(Recommended)` on the preferred option, `multiple: true` only for combinable choices. Batch all questions into one call.

**Decide and record one line:**

- naming, layout, helper extraction, test placement;
- index/schema detail the spec leaves open;
- one of two equally valid implementations;
- order of independent phases;
- wave safety, worker cap, slice boundaries, barrier tasks (record write-set proof);
- implementation approach for Loop A MEDIUM/LOW; the finding must still be fixed or evidenced as rejected;
- anything resolvable from code or constitution.

State the decision and reason. Defer non-blocking questions, finish independent work, then ask once. Ask at close-out whether to close the spec unless PR + approved merge already authorizes it.

## §10 Report

Follow the report language in `AGENTS.md` (currently Vietnamese). Keep it short:

- what shipped, by commit (per-phase or single Loop B commit)
- the commit mode chosen in §2.1 and the execution mode chosen in §2.2, the evidence-based recommendations, and the developer's answers or fallbacks
- Loop A artifact commit SHA, or "no Loop A artifact changes"
- Loop A findings: fixed/rejected; every finding must be resolved and no CRITICAL/HIGH may remain
- the gate result, and any §3 step you skipped
- the wave schedule: phases run in parallel, barrier tasks, worker cap, conflicts/scope violations, direct-mode phases, and any fallback to serial
- `meta.json` status: closed/left open and why; any reopen and its reason
- what is NOT done and why
- decisions you made alone, with reasons
- what needs the developer

Report verification honestly. If a check did not run, say it did not run. A green gate with no real end-to-end path is not a verified feature — see `references/verification.md`.
