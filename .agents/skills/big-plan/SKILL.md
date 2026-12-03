---
name: big-plan
description: Plan and orchestrate a multi-step initiative in goto as a DAG of vertical slices. Chains dependent steps as Stacked PRs (git + gh pr create --base) and isolates independent steps in sibling git worktrees so multiple agents or sessions can work in parallel safely.
argument-hint: "plan|status|restack|cleanup [initiative slug or description]"
---

# Big plan (DAG + Stacked PRs + Parallel Worktrees)

Use when an initiative spans multiple vertical slices that should ship as small reviewable PRs — stacked when dependent, parallelized in `git worktree` folders when independent. Work tracking in `goto` is **ad-hoc** (no `.docs/roadmap.md`).

## Phase 1: Design the DAG & Ephemeral Tracker (`plan`)
1. **Load context**: Run `load-context` across all affected areas.
2. **Slice vertically**: Break the initiative into small, compilable, testable vertical slices (`S1..Sn`), each shipping its `src/core/` + `src/cmd/` + `tests/` changes together. Never slice horizontally.
3. **Classify dependencies**:
   - **Dependent edge (`S2` depends on `S1`)** → **Stacked PR** (max 3–4 PRs deep before merging the base).
   - **Independent steps (`S3` ∥ `S4`)** → **Parallel `git worktree`** (sibling folders `../wt-<slug>-s3`, `../wt-<slug>-s4`).
4. **Reserve shared resources upfront**:
   - Pre-assign `Dn` numbers in the tracker if multiple parallel steps introduce new `.docs/architecture.md` decisions.
   - Note that tests share `<UserConfigDir>/goto/goto-run-testing` and `<TempDir>/goto-cli-<uid>`: serialize concurrent `./check-coverage.sh` runs across worktrees using `flock /tmp/goto-test.lock ./check-coverage.sh`.
5. **Write the ephemeral tracker** at `.docs/wayfinder/<slug>.md` (never commit this file — remove on `cleanup`):

```markdown
# Big Plan: <Initiative Title>

- **Slug**: `<slug>`
- **Reserved Dn**: `D8` (S1), `D9` (S3)

| Step | Title | Depends On | Mode | Branch | Base | Worktree | Status | PR |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| S1 | Core domain slice | — | main-wt | `feat/<slug>-s1` | `main` | `.` | `pending` | — |
| S2 | CLI + completion slice | S1 | stacked | `feat/<slug>-s2` | `feat/<slug>-s1` | `.` | `pending` | — |
| S3 | Independent slice | — | worktree | `feat/<slug>-s3` | `main` | `../wt-<slug>-s3` | `pending` | — |
```

Present the DAG (with a Mermaid `flowchart LR`) and tracker to the user and wait for approval before spawning branches/worktrees.

## Phase 2: Execute Steps (Stacked PRs & Parallel Worktrees)

### A. Dependent Step → Stacked PR
```bash
git switch -c feat/<slug>-s2 feat/<slug>-s1
# Implement (update VersionGoto if src/ changed), run test-runner + code-reviewer, commit atomically (NO EMOJIS):
git push -u origin feat/<slug>-s2
gh pr create --base feat/<slug>-s1 --title "feat(<scope>): <S2 title>" --body "Stacked on #<S1-PR>."
```

### B. Independent Step → Parallel Worktree
```bash
git fetch origin
git worktree add ../wt-<slug>-s3 -b feat/<slug>-s3 origin/main
```
- Serialize test runs across worktrees with `flock /tmp/goto-test.lock ./check-coverage.sh` so `goto-run-testing` does not collide.
- Each parallel agent runs `test-runner` → `code-reviewer` + `sonar-reviewer` (+ `security-auditor` if relevant) → `doc-editor` and opens its PR against `main`.
- Update `Status` and `PR` in `.docs/wayfinder/<slug>.md` as each step finishes.

## Phase 3: Restack After Base Merge (`restack`)
```bash
git fetch origin
git rebase --onto origin/main feat/<slug>-s1 feat/<slug>-s2
git push --force-with-lease origin feat/<slug>-s2
gh pr edit feat/<slug>-s2 --base main
```

## Phase 4: Close & Cleanup (`cleanup`)
Once all steps are merged:
1. Remove sibling worktrees: `git worktree remove ../wt-<slug>-<step>` and `git worktree prune`.
2. Run `doc-editor` for a final consistency pass across `.docs/*.md` and `.docs/context.md`.
3. Delete `.docs/wayfinder/<slug>.md`.
