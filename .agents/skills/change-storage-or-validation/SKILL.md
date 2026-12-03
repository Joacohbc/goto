---
name: change-storage-or-validation
description: Modify GotoPath schema, validation invariants, Sonic JSON persistence, temporal directory storage, or backup/restore logic safely without breaking store integrity or filesystem security.
---

# Change storage, persistence, or validation

Use whenever touching `src/gpath/`, `src/utils/storage.go`, `src/core/backup.go`, or `src/core/restore.go`.

## 1. Entry Architectural Rules
- **Single source of domain validation**: All path, abbreviation, index, and duplicate checks live in `src/gpath/validate.go` and `src/gpath/gotoPath.go`. Never duplicate validation logic in `src/cmd/` or `src/core/`.
- **Sonic streaming I/O**: `src/gpath/store.go` and `src/core/restore.go` use `bufio` + `github.com/bytedance/sonic` (`ConfigDefault` for indented writes, `ConfigFastest` for reads). Keep JSON backward-compatible with existing `goto-paths.json` files (`[{"path":"...","abbreviation":"..."}]`).

## 2. Inviolable Domain & Security Invariants
- **Non-empty & unique store (`CheckRepeatedItems`)**: `len(gpaths) == 0` is forbidden; duplicate `Path` or duplicate `Abbreviation` is forbidden. Both `LoadGPathsFile` and `SaveGPathsFile` MUST enforce `CheckRepeatedItems`.
- **Abbreviation rules (`ValidAbbreviationVar`)**: trimmed, non-empty, no spaces, and MUST NOT parse as an integer (`strconv.Atoi`), so abbreviations never shadow 0-based numeric indices.
- **Path rules (`ValidPathVar`)**: trimmed, cleaned, exists on disk, `info.IsDir()`, and resolved to an absolute path.
- **File permissions (`0600`)**: `SaveGPathsFile` MUST keep `0600` permissions on `goto-paths.json` and backups.
- **Temporal directory hardening (`GetSecureTempFile`)**: prefer `XDG_RUNTIME_DIR/goto-cli` (only if absolute), fallback to `<os.TempDir()>/goto-cli-<uid>`, create atomically with `os.Mkdir(..., 0700)`, inspect with `os.Lstat` (never follow symlinks), and enforce `0700`.
- **Backup safety**: `BackupGPaths` MUST fail if the destination file already exists (never overwrite). `RestoreGPaths` MUST reject directories and save via `utils.UpdateGPaths`.
- **Test isolation**: preserve `testing.Testing() || os.Getenv(TESTING_ENV_VAR) == TESTING_ENV_VAR_VALUE` routing to `goto-run-testing` in `SetupConfigFile()`.

## 3. Verification Matrix
- Unit tests in `src/gpath/validate_test.go` for every validation edge case (empty, whitespace, numeric abbreviation, non-existent path, file instead of directory, out-of-bounds index, empty slice, duplicate path, duplicate abbreviation).
- E2E tests in `tests/store_test.go`, `tests/config_test.go`, `tests/valid_test.go`, `tests/backup_test.go`, `tests/restore_test.go`.
- Update `VersionGoto` in `src/cmd/version.go`.
- Run `go test -v ./src/...` and `./check-coverage.sh --sort`.

## 4. Documentation Impact
- Update `.docs/domain-model.md` (entity, defaults, invariants, storage paths).
- Update `.docs/security.md` if permissions, symlink checks, or backup rules changed.
- Update `.docs/context.md` if domain terminology changed.
