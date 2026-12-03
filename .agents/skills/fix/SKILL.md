---
name: fix
description: Apply a small, localized surgical change (bugfix, CLI copy tweak, flag fix, small polish) with minimal blast radius and zero ceremony. Automatically escalates to /task plan if the change exceeds surgical boundaries.
argument-hint: "[short description or bug report]"
---

# Surgical fix

Fast-track workflow for tightly scoped, localized changes. No Task Card, no formal plan, no heavy retrospective.

## Escalation Guardrail (Check First)
Stop immediately and escalate to `/task plan` if **any** of these conditions hold:
- The change touches **more than 3 code files** or crosses multiple architectural layers (`src/cmd/` + `src/core/` + `src/gpath/`).
- It alters **the JSON store format, Exit Code 2 protocol, shell RC sentinel format, or security invariants** (`0600`/`0700`, `os.Lstat`, `sha256:` verification).
- It depends on an **unsettled architectural/product decision**.

## Steps
1. **Minimal context**: Run `load-context` strictly for the exact area and read only the target file and its direct callers.
2. **Reproduce (for bugs)**: Write a targeted failing test in `tests/` (or `src/gpath/`) first.
3. **Surgical patch**: Apply the smallest change that fixes the root cause. If any file under `src/` changed, update `VersionGoto` in `src/cmd/version.go`. **Strictly forbid drive-by refactors, unrelated renames, or opportunistic cleanup** outside the exact seam.
4. **Targeted verification**: Run `test-runner` on the affected test suite and `./check-coverage.sh`.
5. **Docs (only if needed)**: Run `doc-editor` *only* if documented behavior or `.docs/context.md` changed.
6. **Commit**: Create one atomic Conventional Commit (`fix(...)` or `chore(...)`) in English explaining the *why* (**NO EMOJIS**). Ask before pushing.
