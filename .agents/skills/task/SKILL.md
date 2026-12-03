---
name: task
description: Work a task end to end in four phases - plan (read-only context, acceptance criteria, tests first, contracts, Dn decisions), approve (create branch, implement plan, green tests via test-runner), review (code-reviewer + security-auditor when relevant, fix blockers/majors, re-verify), and finish (doc-editor, systemic retrospective, atomic commits and PR).
argument-hint: "plan|approve|review|finish [task description]"
---

# Task workflow

Run the phase named in `$ARGUMENTS` (`plan`, `approve`, `review`, or `finish`). Never skip a phase silently. Work tracking in `goto` is **ad-hoc / organic** (no `.docs/roadmap.md`).

## plan (read-only — no branch, no code edits)
1. **Clarify goal and scope** directly with the user if anything is ambiguous.
2. **Run `load-context`** for all affected areas, then read the real code that will change and its callers.
3. **For a bug, identify how to reproduce it** (failing test in `tests/` or `src/gpath/` or deterministic steps).
4. **Design against invariants**:
   - **Tests first**: E2E test in `tests/` (using `resetConfigFile`, `captureOutput`, or `RunExpectedExit` as needed) and unit test in `src/gpath/` when touching validation/store.
   - Follow the relevant project action skills (`add-command`, `change-storage-or-validation`, `modify-shell-integration`).
   - Verify `AGENTS.md` mandates: no `fmt.Print*` in `src/core/`, zero new dependencies in `go.mod`, and remember `VersionGoto` in `src/cmd/version.go` must be updated if `src/` changes.
   - Ask the user about unsettled design choices and note any new `Dn` decision to record in `.docs/architecture.md`.
5. **Present the Task Card + Plan in chat** (`Task`, `Areas`, `Acceptance`, `Steps`, `Tests`, `Docs`, `Decisions`, `Risks`, `Out of scope`) and wait for `/task approve`. Never commit plan files into the repo (if pausing across sessions, you may persist an ephemeral copy in `.docs/wayfinder/<slug>.md` and delete it on `finish`).

## approve (branch + implement + green tests)
1. **Check the working tree** (`git status`). Never stash, reset, or delete branches without asking.
2. **Create a branch** from up-to-date `main`: `git fetch origin && git switch -c <type>/<short-slug> origin/main`.
3. **Implement the approved plan** following tests-first and the applicable project action skills. Update `VersionGoto` in `src/cmd/version.go` if any file under `src/` changed.
4. **Verify**: Run `test-runner` (`./check-coverage.sh` + `go test ./src/...`) until everything is green.

## review (audit + remediate)
1. **Audit**: Run `code-reviewer` and `sonar-reviewer` on `git diff main...HEAD`, plus `security-auditor` if the diff touches `storage.go`, `store.go`, `self_update.go`, `init.go`, `install.sh`, or `uninstall.sh`.
2. **Remediate**: Fix every `blocker` and `major` finding (and any `minor` worth addressing).
3. **Re-verify**: Re-run `test-runner` (and `sonar-reviewer` / `security-auditor` if flagged) so the branch stays green.

## finish (docs + retrospective + commit & PR)
1. **Docs & Cleanup**: Run `doc-editor` to update affected `.docs/*.md` files, `.docs/context.md`, and record new `Dn` entries in `.docs/architecture.md`. Remove any ephemeral `.docs/wayfinder/<slug>.md` file if one was created.
2. **Retrospective**:
   - Classify any mistake, user correction, or misleading doc as **one-off** (do nothing) or **systemic** (likely to happen again to another agent).
   - For systemic items only, propose the smallest effective fix in this order: 1) clarify the misleading sentence in the existing `.docs/` file; 2) add a mechanical test; 3) add one line in the `.docs/` file that owns the topic. A new `AGENTS.md` rule is the last resort.
3. **Commit & PR**: Create atomic Conventional Commits in English explaining the *why* (**NO EMOJIS** in commits or PRs), present the summary (`Summary`, `Tests`, `Review`, `Docs`, `Retrospective`), and ask before pushing or opening a PR.
