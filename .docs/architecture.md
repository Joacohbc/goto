# Arquitectura y decisiones (`D1–D9`)

## Visión general y capas

```mermaid
flowchart TD
    Shell["Shell wrapper (alias.sh)"] -->|invoca binario y evalúa exit code| Main["src/main.go"]
    Main --> Cmd["src/cmd/ (Cobra CLI, flags, stdout, exit codes)"]
    Cmd -->|llama casos de uso| Core["src/core/ (Lógica de negocio, Notifier)"]
    Cmd -->|helpers de flags y rutas| Utils["src/utils/ (storage.go, flags.go)"]
    Core -->|carga y guarda almacén| Utils
    Core -->|validación y entidades| GPath["src/gpath/ (GotoPath, validate, store, search)"]
    Utils -->|JSON I/O con Sonic| GPath
    Core -.->|mensajes asíncronos| Notifier["core.Notifier -> core.MessageHandler"]
    Notifier -.->|imprime en stdout| Cmd
```

### Responsabilidades y límites estrictos

1. **`src/main.go`**: único punto de entrada; delega en `cmd.StartExecution()`.
2. **`src/cmd/` (Capa de presentación CLI)**:
   - Define los comandos de Cobra, sus alias, validaciones de argumentos/banderas (`PreRun`, `Args`), autocompletado (`ValidArgsFunction`, `RegisterFlagCompletionFunc`) y salida por consola.
   - Es la **única capa autorizada a imprimir en `stdout`/`stderr`** y a invocar `os.Exit` (`cobra.CheckErr` sale con `1`, `runRoot` sale con `2` o `0`).
   - No debe contener lógica de negocio.
3. **`src/core/` (Capa de negocio)**:
   - Implementa todos los casos de uso de forma independiente de Cobra (`ResolvePath`, `AddPath`, `DeletePath`, `UpdatePath`, `ListPaths`, `SearchPath`, `ValidatePaths`, `BackupGPaths`, `RestoreGPaths`, `InitializeConfig`, `UpdateBinary`).
   - **Prohibido imprimir directamente** (`fmt.Print*`, `fmt.Fprint*`, `log.Print*`). Para emitir progreso hacia el usuario, recibe un `chan<- Message` y utiliza `core.NewNotifier(msgChan)`.
   - Construir errores con `fmt.Errorf` o `errors.New` sí está permitido.
4. **`src/gpath/` (Dominio y persistencia JSON)**:
   - Define `GotoPath`, las reglas de validación (`ValidPathVar`, `ValidAbbreviationVar`, `IsValidIndex`, `CheckRepeatedItems`), la búsqueda por índice/abreviatura (`GetPathFromIndexOrAbbreviation`) y la serialización JSON en streaming con `github.com/bytedance/sonic` (`SaveGPathsFile`, `LoadGPathsFile`, `CreateGotoPathsFile`).
5. **`src/utils/` (Infraestructura de almacenamiento)**:
   - `storage.go`: resuelve `configDir`, `gotoPathsFile`, `tempGotoPathsFile` y `gotoPathsFileBackup` de forma perezosa/explícita (`SetupConfigFile() error`), sin I/O ni `log.Fatalf` en `init()`, detecta entorno de pruebas (`testing.Testing()` o `GOLANG_GOTO_APP_TESTING=1`) y garantiza la existencia de los archivos JSON iniciales.
   - Los helpers de banderas de Cobra viven exclusivamente en `src/cmd/flags.go`, manteniendo `src/utils/` y `src/core/` completamente libres de Cobra.

## Protocolo de integración con la shell (Exit Code 2)

Un proceso hijo en Unix/POSIX no puede modificar el directorio de trabajo (`cwd`) de la shell padre. Goto resuelve esto dividiendo responsabilidades entre el binario compilado y la función `goto()` generada en `<configDir>/alias.sh`:

```mermaid
sequenceDiagram
    participant U as Usuario
    participant S as Shell (alias.sh: goto())
    participant B as Binario Go (goto.bin)
    U->>S: goto docs / goto list
    S->>B: OUTPUT=$("$GOTO_FILE" "$@")
    alt Ruta resuelta sin -q/-s
        B-->>S: stdout = "/abs/path", exit 2
        S->>S: _goto_cd -- "$OUTPUT" (builtin cd en Zsh, command cd en Bash/POSIX)
        S-->>U: "Go to: /abs/path" (solo si stdout es TTY)
    else Error de validación o ejecución
        B-->>S: stdout/stderr = error, exit 1
        S-->>U: imprime "$OUTPUT", return 1
    else Comando informativo o -q/-s
        B-->>S: stdout = resultado, exit 0
        S-->>U: imprime "$OUTPUT"
    end
```

`alias.sh` además delega los usos nativos POSIX de `cd` (sin argumentos, `-`, `--`, `-P`, `-L`) directamente a `_goto_cd "$@"` (`builtin cd` en Zsh —donde `command cd` busca un binario externo en `$PATH`— y `command cd` en Bash/POSIX), define `alias cdt="goto -t"` y carga `completion.bash` o `completion.zsh` si existen en `<configDir>`. Salvo que se ejecute `goto init --no-cd-alias`, `alias.sh` define `alias cd="goto"` únicamente en terminales interactivas humanas (`[ -t 0 ] && [ -t 1 ]`, `TERM != "dumb"` y sin variables de opt-out/CI/agentes como `GOTO_NO_CD_ALIAS`, `CI`, `CLAUDECODE`, `CURSOR_AGENT`, `ANTIGRAVITY_AGENT`, `CODEX`, `AIDER` u `OPENCODE`). En el archivo RC de la shell del usuario (`~/.bashrc`, `~/.zshrc`, `~/.config/fish/config.fish`, `~/.profile`, `~/.tcshrc`, `~/.cshrc`, `~/.kshrc`), `goto init` administra un bloque delimitado por `# >>> goto initialize >>>` y `# <<< goto initialize <<<`.

## Canal asíncrono de mensajes (`Notifier` / `MessageHandler`)

Definido en [src/core/messages.go](file:///home/joaco/projects/goto/src/core/messages.go):
- `src/cmd/` instancia `core.NewMessageHandler(consumeFunc)`, que lanza una goroutine consumiendo de `msgChan`.
- `src/cmd/` pasa `handler.Channel()` a funciones de `src/core/` (`InitializeConfig`, `UpdateBinary`).
- `src/core/` envuelve el canal en `core.NewNotifier(msgChan)` y envía eventos con niveles `Info`, `Success`, `Warning`, `Alert`. Si `msgChan == nil`, `Notify` es un no-op seguro.
- `src/cmd/` **siempre** llama a `handler.CloseAndWait()` antes de evaluar `cobra.CheckErr(err)` para asegurar que todos los mensajes se impriman sin condiciones de carrera ni fugas de goroutines.

## Decisiones de arquitectura (`D1–D9`)

- **D1 — Código de salida `2` como señal de cambio de directorio**: Se eligió `os.Exit(2)` en `runRoot` en lugar de prefijos de texto o `eval` sobre la salida del binario. Evita inyección de comandos en la shell y separa inequívocamente navegación (`2`), éxito informativo (`0`) y error (`1`).
- **D2 — Separación estricta `src/cmd/` vs. `src/core/` con `Notifier`**: Mantener `src/core/` libre de Cobra y de `fmt.Print*` permite invocar la lógica de negocio directamente en pruebas y garantiza que la capa CLI controle todo el formato de salida.
- **D3 — Cero dependencias nuevas (solo Cobra y Sonic)**: El proyecto fija Go 1.27 y restringe `go.mod` a `github.com/spf13/cobra` y `github.com/bytedance/sonic` (más la biblioteca estándar, como `encoding/json` en `self_update.go` para la respuesta de la API de GitHub) para mantener el binario pequeño, auditable y rápido de compilar.
- **D4 — Sonic en streaming para `goto-paths.json`**: `gpath/store.go` y `core/restore.go` usan `bufio.NewWriter`/`bufio.NewReader` con `sonic.ConfigDefault`/`sonic.ConfigFastest` para minimizar latencia en cada invocación de `cd`/`goto`.
- **D5 — Almacén temporal seguro en `XDG_RUNTIME_DIR` con respaldo por UID**: Para soportar sesiones efímeras (`-t`) que desaparecen al reiniciar sin exponer archivos en `/tmp` compartido, `GetSecureTempFile` prioriza `XDG_RUNTIME_DIR/goto-cli` y recurre a `<TempDir>/goto-cli-<uid>`, verificando permisos `0700` con `os.Lstat` (véase [security.md](security.md)).
- **D6 — Bloques centinela idempotentes en archivos RC de shell**: `goto init` y `uninstall.sh` operan entre `# >>> goto initialize >>>` y `# <<< goto initialize <<<` para permitir re-ejecuciones idempotentes y desinstalación limpia sin dañar el resto de la configuración del usuario.
- **D7 — `src/cmd/*` excluido de la métrica de cobertura**: Tanto `check-coverage.sh` como `sonar-project.properties` excluyen `src/cmd/*` de la cobertura porque la capa de presentación es un adaptador delgado de Cobra que invoca `os.Exit`; la cobertura mide la lógica real en `src/core/`, `src/gpath/` y `src/utils/`.
- **D8 — Activación condicionada de `alias cd="goto"` y delegación POSIX**: Sobrescribir `cd` incondicionalmente rompe agentes de código, scripts no interactivos y capturas de `stdout` (por prioridad de abreviaturas sobre carpetas locales y salida extra `Go to:`). Por ello `alias.sh` solo activa `alias cd="goto"` cuando stdin/stdout son TTY humanos fuera de agentes/CI (y permite omitirlo permanentemente con `goto init --no-cd-alias` o por sesión con `GOTO_NO_CD_ALIAS=1`), además de delegar `cd`, `cd -`, `cd --`, `cd -P` y `cd -L` mediante `command cd` para evitar recursión y mantener compatibilidad POSIX.
- **D9 — Inicialización explícita/perezosa de almacenamiento y desacoplamiento de Cobra en `src/utils/`**: `src/utils/storage.go` ya no ejecuta `init()` con I/O de disco ni `log.Fatalf`, devolviendo errores desde `SetupConfigFile() error` y difiriendo la inicialización al primer acceso para que `src/cmd/` sea la única capa que imprime o termina el proceso. Además, los helpers de banderas de Cobra se movieron a `src/cmd/flags.go`, eliminando la dependencia transitiva de Cobra en `src/utils/` y `src/core/`.
