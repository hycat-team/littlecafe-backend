# `speckit-plan` Delta

Apply these additions before generating `plan.md`.

## Add before plan generation

1. Resolve the feature with `pwsh scripts/speckit/team-feature.ps1 resolve -Json`. If resolution fails, STOP and report the error.
2. Require `spec.md`. If it is missing, STOP and ask the developer to run `speckit-specify`; do not create the spec from this skill.
3. Require a completed clarification pass:
   - `spec.md` has a `## Clarifications` section with at least one recorded
     clarification; and
   - no `[NEEDS CLARIFICATION` marker remains.
4. If clarification is incomplete, STOP and ask whether to bypass it. If the developer approves, record the bypass and its reason in the plan/report; do not continue silently.
5. After the spec and clarify gates pass, load the `plan-template` through `.specify/scripts/powershell/resolve-template.ps1` and generate `plan.md`. Never edit the managed `.specify/templates/plan-template.md` directly.

`plan` is the earliest phase the orchestration skill may start. It must never start with `specify`.
