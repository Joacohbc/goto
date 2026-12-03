---
name: load-context
description: Read the documentation in .docs/ that governs the code you are about to touch, and only that. Maps an area (CLI commands, core logic, gpath storage/validation, shell integration, self-update, security, CI/tests) to the .docs/ sections, glossary terms, and action skills that apply. Use before planning or editing code, or when checking which docs a change affects.
---

# Load the context for a change

Goal: before writing code, know the domain rules, architectural contracts, and invariants of the area you will touch, without reading all of `.docs/`.

## Steps

1. **Name the areas.** From the task description or the files you expect to change, pick every matching row of the table below.
2. **Read `AGENTS.md`** if it is not already in context.
3. **Read the documents of each area.** Read only the listed sections.
4. **Look up domain terms** of the task in `.docs/context.md`, and use those exact names in code.
5. **Verify architectural constraints** directly in `.docs/architecture.md` (work tracking in this repository is ad-hoc — there is no `.docs/roadmap.md`).
6. **Read the code you will change**, plus one existing example of the same kind to match its idiom.

## Area → documents & action skills

| Area (packages, domain flows, files) | Read |
| --- | --- |
| CLI commands, Cobra flags, exit codes, completions (`src/cmd/`, `src/utils/flags.go`) | `.docs/product.md`, `.docs/architecture.md` § Protocolo / Capas, `.docs/code-conventions.md`; skill `add-command` |
| Core business logic & `Notifier` (`src/core/` except `init.go`/`self_update.go`) | `.docs/domain-model.md`, `.docs/architecture.md` § Notifier, `.docs/code-conventions.md` |
| `GotoPath` entity, validation, Sonic JSON store, temp dir, backup/restore (`src/gpath/`, `src/utils/storage.go`, `src/core/backup.go`, `src/core/restore.go`) | `.docs/domain-model.md`, `.docs/security.md` § 1–2; skill `change-storage-or-validation` |
| Shell wrapper, `alias.sh`, RC sentinels, completions, install/uninstall (`src/core/init.go`, `src/cmd/init.go`, `src/cmd/root.go`, `install.sh`, `uninstall.sh`) | `.docs/architecture.md` § Protocolo de integración con la shell, `.docs/security.md` § 4, `.docs/dev-environment.md`; skill `modify-shell-integration` |
| Self-update & checksum verification (`src/core/self_update.go`, `src/cmd/self_update.go`) | `.docs/security.md` § 3, `.docs/architecture.md` § Notifier, `.docs/dev-environment.md` § CI/CD |
| Build scripts, versioning, CI/CD (`src/cmd/version.go`, `build*.sh`, `.github/workflows/`, `sonar-project.properties`) | `.docs/dev-environment.md`, `.docs/code-conventions.md` § Versionado |
| E2E tests, unit tests, coverage (`tests/`, `src/gpath/validate_test.go`, `check-coverage.sh`) | `.docs/testing.md` |

The same table tells `code-reviewer` and `doc-editor` which documents a change can make stale.

## Output

Report in 4–6 lines:
- the areas and `.docs/` files read;
- the domain/architectural rules that constrain this task (with doc references);
- any contradiction between `.docs/` and code (the code wins; flag the doc for `doc-editor`).
