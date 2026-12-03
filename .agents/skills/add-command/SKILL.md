---
name: add-command
description: Add or modify a Cobra CLI command, flag, or shell completion in goto while enforcing strict src/cmd vs src/core separation, Notifier messaging, Exit Code 2 safety, VersionGoto updates, and E2E test coverage.
---

# Add or modify a CLI command

Use whenever adding a new subcommand, changing flags/aliases, or adjusting CLI behavior in `src/cmd/` and `src/core/`.

## 1. Entry Architectural Rules
- **Strict layer split**: Business logic lives in `src/core/<feature>.go` (zero Cobra imports, zero `fmt.Print*`/`fmt.Fprint*`/`log.Print*`). Cobra wiring, flag parsing, exit codes, and output formatting live in `src/cmd/<feature>.go`.
- **Zero new dependencies**: Use only Go 1.27 stdlib, `github.com/spf13/cobra`, and `github.com/bytedance/sonic`.
- **Exit Code 2 safety**: Only `runRoot` (without `-q`/`-s`) may call `os.Exit(2)`. All other subcommands exit `0` on success and `1` on error (via `cobra.CheckErr`).

## 2. Step-by-Step Contract
1. **Core implementation (`src/core/<feature>.go`)**:
   - Accept explicit parameters (`useTemporal bool`, paths, abbreviations, indices) — never `*cobra.Command`.
   - Load/save via `utils.LoadGPaths(useTemporal)` and `utils.UpdateGPaths(useTemporal, gpaths)`.
   - If the operation emits multi-step user progress, accept `msgChan chan<- Message` and use `core.NewNotifier(msgChan)`.
2. **CLI wiring (`src/cmd/<feature>.go`)**:
   - Register command on `RootCmd` in `init()`.
   - Reuse flag constants from `src/utils/flags.go` (`FlagPath`, `FlagAbbreviation`, `FlagIndex`, `FlagTemporal`) and `utils.TemporalFlagPassed(cmd)`.
   - Enforce mutually exclusive flag combinations in `PreRun` (matching `src/cmd/delete.go` / `src/cmd/search.go`).
   - If using `core.MessageHandler`, always call `handler.CloseAndWait()` **before** `cobra.CheckErr(err)`.
3. **Shell completion**:
   - Wire `ValidArgsFunction` for positional args and `RegisterFlagCompletionFunc` for flags (reusing `CompleteAbbreviationFlag` and `CompleteDirectoryFlag` from `src/cmd/root.go`).
4. **Versioning**:
   - Update `VersionGoto` in `src/cmd/version.go` (mandatory whenever `src/` is modified).

## 3. Verification Matrix
- Add/update E2E tests in `tests/<feature>_test.go`:
  - Happy path for both persistent (`temporalDir = false`) and temporal (`temporalDir = true`) stores using `resetConfigFile(t, ...)`.
  - Output verification via `captureOutput(...)`.
  - Invalid flag/arg error paths using `RunExpectedExit(t, testName, envKey)` (which sets `GOLANG_GOTO_APP_TESTING=1`).
  - Completion tests in `tests/completion_test.go` if `ValidArgsFunction` or flag completions changed.
- Run `./check-coverage.sh --sort` and verify new `src/core/` logic is covered (`src/cmd/*` is excluded from coverage).

## 4. Documentation Impact
- Update `.docs/product.md` (command table, flags, completions).
- Update `.docs/context.md` if new domain terms were introduced.
- Update `README.md` if user-facing CLI usage changed.
