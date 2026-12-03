# Convenciones de código y flujo de trabajo

## Estándares de lenguaje y dependencias

- **Versión de Go**: usar estrictamente **Go 1.25** (`go.mod`).
- **Cero dependencias nuevas**: utilizar exclusivamente la biblioteca estándar de Go y las dependencias existentes en `go.mod` (`github.com/spf13/cobra` y `github.com/bytedance/sonic`).
- **Consistencia de diseño (`hbc-code-design`)**:
  - Código autoexplicativo con nombres claros que reflejen el dominio (`GotoPath`, `ResolvePath`, `CheckRepeatedItems`, `IsValidIndex`).
  - Flujo de control plano mediante cláusulas de guarda (evitar anidamiento profundo).
  - Evitar sobre-abstracción: mantener funciones directas y cohesionadas dentro de cada caso de uso de `src/core/`.

## Reglas de capas y mensajería

- **`src/core/` nunca imprime directamente**: está prohibido usar `fmt.Print*`, `fmt.Fprint*` o `log.Print*` en `src/core/`.
  - Para comunicar progreso al usuario desde operaciones largas (`InitializeConfig`, `UpdateBinary`), recibir `msgChan chan<- Message` y usar `core.NewNotifier(msgChan)` (`Info`, `Success`, `Warning`, `Alert`).
  - Construir errores con `fmt.Errorf` o `errors.New` sí está permitido.
  - En `src/cmd/`, crear un `core.NewMessageHandler(...)`, pasar `handler.Channel()` y **siempre** llamar a `handler.CloseAndWait()` antes de `cobra.CheckErr(err)`.
- **Lógica fuera de `src/cmd/`**: los archivos en `src/cmd/` deben limitarse a parsear banderas/argumentos, validar precondiciones CLI (`PreRun`, `Args`), configurar autocompletado, invocar `src/core/` y formatear la salida o código de salida.
- **Constantes de banderas compartidas**: usar `utils.FlagPath`, `utils.FlagAbbreviation`, `utils.FlagIndex` y `utils.FlagTemporal` en lugar de literales sueltos.

## Regla de versionado (`VersionGoto`)

- `VersionGoto` en [src/cmd/version.go](file:///home/joaco/projects/goto/src/cmd/version.go) se mantiene como `var VersionGoto = "unknown"` en el código fuente y se inyecta dinámicamente en compilaciones y releases mediante `-ldflags="-X 'goto/src/cmd.VersionGoto=$VERSION'"` (`build.sh` y `.github/workflows/release.yml`). No es necesario editar manualmente `src/cmd/version.go` en cada PR.

## Matriz de idiomas

| Artefacto | Idioma |
| --- | --- |
| Código fuente, identificadores, errores, ayuda CLI, logs | Inglés |
| `AGENTS.md`, `.agents/skills/**`, `.agents/agents/**` | Inglés |
| Commits y títulos/descripciones de PR | Inglés |
| `.docs/*.md` y conversación con el usuario | Español neutro estándar (sin regionalismos ni voseo) |

## Commits y Pull Requests

- Utilizar **Conventional Commits** (`feat`, `fix`, `refactor`, `test`, `docs`, `build`, `chore`) explicando el *porqué* del cambio.
- **PROHIBIDO usar emojis** en mensajes de commit, títulos de PR o descripciones de PR.
