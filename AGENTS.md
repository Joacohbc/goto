# AGENTS.md — Goto

Goto is a minimalist Go 1.27 CLI Path Manager that indexes directories under abbreviations and 0-based indices, persisting them in JSON (`github.com/bytedance/sonic`) and integrating with POSIX shells via Cobra (`github.com/spf13/cobra`) and an Exit Code 2 shell wrapper (`alias.sh`).

This file holds the rules an agent must follow. Detailed documentation lives in `.docs/` (Spanish) and the domain vocabulary in `.docs/context.md`.

## Where to look

| Need | Read |
| --- | --- |
| Product purpose, commands, flags, shell UX | `.docs/product.md` |
| Layers, Exit Code 2 protocol, `Notifier`, decisions `D1–D7` | `.docs/architecture.md` |
| `GotoPath` entity, validation invariants, resolution & update modes | `.docs/domain-model.md` |
| Domain vocabulary (ubiquitous language) | `.docs/context.md` |
| Filesystem permissions, temp dir hardening, self-update integrity | `.docs/security.md` |
| Go 1.27 style, `hbc-code-design`, messaging & versioning rules | `.docs/code-conventions.md` |
| Build scripts, manual install, `install.sh`/`uninstall.sh`, CI/CD | `.docs/dev-environment.md` |
| E2E test suite, coverage exclusions, `RunExpectedExit`, isolation | `.docs/testing.md` |

## Commands

- **Run full E2E test suite with coverage**: `./check-coverage.sh` (or `./check-coverage.sh --sort`)
- **Run unit tests (`src/gpath`)**: `go test -v ./src/...`
- **Build binary**: `go build -ldflags="-X 'goto/src/cmd.VersionGoto=<version>'" -o ./goto src/main.go`
- **Local end-to-end install test**: `./build-for-testing.sh` (note: runs `./uninstall.sh` and installs into `~/.local/bin/goto` + `goto init`)

## Architecture in five lines

- **`src/cmd/` (Cobra CLI)**: sole presentation layer; handles flags, autocompletion, exit codes (`0`, `1`, `2`), and terminal output. Never put business logic here.
- **`src/core/` (Business Logic)**: framework-agnostic use cases (`ResolvePath`, `AddPath`, `DeletePath`, `UpdatePath`, `ListPaths`, `SearchPath`, `ValidatePaths`, `BackupGPaths`, `RestoreGPaths`, `InitializeConfig`, `UpdateBinary`). Never prints directly; streams status via `core.Notifier`.
- **`src/gpath/` (Domain & Persistence)**: `GotoPath` struct, validation invariants (`ValidPathVar`, `ValidAbbreviationVar`, `IsValidIndex`, `CheckRepeatedItems`), lookup, and Sonic JSON file I/O.
- **`src/utils/` (Storage & Flag Helpers)**: resolves persistent (`<UserConfigDir>/goto/goto-paths.json`), temporal (`XDG_RUNTIME_DIR/goto-cli` or `<TempDir>/goto-cli-<uid>`), backup, and test-isolated (`goto-run-testing`) paths; provides Cobra flag helpers for `src/cmd/`.
- **Shell Wrapper (`alias.sh`)**: intercepts exit status `2` from `runRoot` to run `cd "$OUTPUT"` in the caller's shell, `1` for errors, and `0` for informational commands.

## MUST (Domain & Architectural Invariants)

- **Go 1.27 & Zero New Dependencies**: strictly use Go 1.27 and existing `go.mod` dependencies (`cobra`, `sonic`).
- **Messaging Contract**: `src/cmd/` is the only layer allowed to print output. All `src/core/` packages MUST emit user-facing progress via `core.Notifier` (defined in `src/core/messages.go`). Creating errors with `fmt.Errorf` or `errors.New` is allowed.
- **Versioning**: whenever source code in `src/` is modified, you MUST update `VersionGoto` in `src/cmd/version.go`.
- **Store Integrity**: `goto-paths.json` can never be empty (`len(gpaths) == 0` is invalid) and can never contain duplicate `Path` or `Abbreviation` values; abbreviations cannot contain spaces or parse as integers (`strconv.Atoi`).
- **Exit Code 2 Protocol**: `runRoot` exits `2` on normal path resolution (and `0` with `-q`/`-s`). Any change to exit codes or `alias.sh` must preserve shell `cd` behavior.
- **Test Isolation**: tests MUST rely on `testing.Testing()` / `GOLANG_GOTO_APP_TESTING=1` (`goto-run-testing`) and never mutate the user's real `~/.config/goto/goto-paths.json`.
- **Tests**: every bug fix ships with a reproducing test in `tests/` (or `src/gpath/`), verified via `./check-coverage.sh`.
- **Docs**: update the affected `.docs/` file and `.docs/context.md` in the same change.

## NEVER

- Print directly (`fmt.Print*`, `fmt.Fprint*`, `log.Print*`) from `src/core/` (temporary local debug prints must never be committed).
- Add new third-party dependencies to `go.mod`.
- Use emojis in commit messages, PR titles, or PR descriptions.
- Allow abbreviations that are numeric or contain whitespace, or allow saving an empty `goto-paths.json`.
- Overwrite an existing backup file in `BackupGPaths` or skip `sha256:` digest verification in `UpdateBinary` when a digest is present.
- Follow symlinks when creating/verifying the temporal directory (`GetSecureTempFile` must use `os.Lstat` and enforce `0700`).

## Languages

- Code, identifiers, logs, CLI help/flags, commits, `AGENTS.md`, skills, subagents: **English**.
- `.docs/*.md`, conversation: **Spanish** (standard neutral Spanish; no regionalisms or voseo).
- Commits follow Conventional Commits (`feat`, `fix`, `refactor`, `test`, `docs`, `build`, `chore`), explain the *why*, and contain **NO EMOJIS**.

## Skills (`.agents/skills/`)

| Skill | Use when |
| --- | --- |
| `load-context` | Before planning, editing, or reviewing any area of `goto` |
| `task` | End-to-end feature or refactor (`plan` → `approve` → `review` → `finish` → `publish`) |
| `fix` | Small, localized surgical fix (<= 3 files, no contract/storage changes) |
| `explain` | Read-only architectural/flow explanation with Mermaid diagrams |
| `validate-idea` | Critically evaluate a raw feature or refactor idea against `.docs/` |
| `big-plan` | Multi-step initiative using Stacked PRs and parallel `git worktree` |
| `add-command` | Adding or modifying a Cobra command, flag, or shell completion |
| `change-storage-or-validation` | Changing `GotoPath`, JSON persistence, validation rules, temp storage, or backup/restore |
| `modify-shell-integration` | Changing `alias.sh`, Exit Code 2 protocol, shell RC sentinels, completions, or install/uninstall scripts |

## Subagents (`.agents/agents/`)

| Agent | Use when |
| --- | --- |
| `test-runner` | Running `./check-coverage.sh` and unit tests with concise pass/fail + coverage output |
| `code-reviewer` | Auditing `git diff` against `AGENTS.md`, invariants, `hbc-code-design`, and `.docs/` freshness |
| `doc-editor` | Syncing `.docs/*.md`, `.docs/context.md`, and `AGENTS.md` after code changes |
| `security-auditor` | Auditing filesystem permissions, temp dir symlink safety, self-update checksums, and shell script quoting |
| `sonar-reviewer` | Validating changes against SonarQube Cloud (`Joacohbc_goto`): `go vet`, non-cmd coverage, cognitive complexity, duplications, and SonarCloud quality gate |

## Workflow

Work tracking in this repository is **ad-hoc / organic** (no `.docs/roadmap.md` or external tracker file).
- Standard task: `/task plan` → `/task approve` → `/task review` → `/task finish` → `/task publish`
- Small surgical fix: `/fix`
- Multi-step / parallel initiative: `/big-plan`
- Discovery & comprehension: `/validate-idea`, `/explain`
