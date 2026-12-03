---
name: modify-shell-integration
description: Modify alias.sh generation, the Exit Code 2 protocol, shell RC sentinel blocks, shell completions, or install.sh/uninstall.sh safely across supported POSIX shells.
---

# Modify shell integration & install scripts

Use whenever touching `src/core/init.go`, `src/cmd/init.go`, `src/cmd/root.go` (exit codes / `ValidArgsFunction`), `install.sh`, `uninstall.sh`, or `build-for-testing.sh`.

## 1. Entry Architectural Rules
- **Exit Code 2 Protocol (`D1`)**: `alias.sh` checks `$? -eq 2` to execute `cd "$OUTPUT"`, `$? -eq 1` to propagate errors, and anything else (`0`) to print output. Never switch to `eval` or change exit code semantics without updating both `src/cmd/root.go` and `generateAliasFile` in `src/core/init.go` simultaneously.
- **Sentinel-managed RC blocks (`D6`)**: `configureShell` (`src/core/init.go`) and `uninstall.sh` MUST agree on the exact markers `# >>> goto initialize >>>` and `# <<< goto initialize <<<` so re-running `goto init` is idempotent and `uninstall.sh` removes the block cleanly.
- **Windows guard**: `InitializeConfig` explicitly returns an error on `runtime.GOOS == "windows"`. Do not silently write Unix RC files on Windows.

## 2. Shell Compatibility & Safety Checklist
- **Supported shells in `configureShell`**: `zsh` (`~/.zshrc`), `bash` (`~/.bashrc`), `fish` (`~/.config/fish/config.fish` + `~/.config/fish/completions/goto.fish`), `dash`/`sh` (`~/.profile`), `tcsh` (`~/.tcshrc`), `csh` (`~/.cshrc`), `ksh` (`~/.kshrc`). Keep `uninstall.sh`'s `CONFIG_FILES` list aligned with `configureShell`.
- **Quoting & safety**:
  - Always quote paths containing spaces (`cd "$OUTPUT"`, `"$GOTO_FILE"`, `"${BINARY_PATH}"`).
  - Keep `set -e` at the top of `install.sh`, `uninstall.sh`, and `build-for-testing.sh`.
  - Ensure `configureShell` prepends `\n` if the target RC file does not end with a newline before appending the sentinel block.
- **Messaging**: All status updates in `src/core/init.go` MUST go through `core.Notifier` (never `fmt.Print*`).
- **Versioning**: Update `VersionGoto` in `src/cmd/version.go` when modifying `src/`.

## 3. Verification Matrix
- Run `tests/init_test.go`, `tests/root_test.go`, and `tests/completion_test.go` via `./check-coverage.sh`.
- Verify bash syntax of shell scripts with `bash -n install.sh uninstall.sh build.sh build-for-testing.sh check-coverage.sh`.
- Verify `security-auditor` reports no unquoted expansions or broken sentinel handling.

## 4. Documentation Impact
- Update `.docs/architecture.md` (§ Protocolo de integración con la shell) and `.docs/dev-environment.md` (scripts / manual install).
- Update `.docs/security.md` (§ 4) if shell hardening rules changed.
