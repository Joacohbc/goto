# Producto y flujos funcionales

**Goto** es una herramienta CLI minimalista en Go para gestionar alias e índices de directorios y navegar entre ellos desde la terminal sin escribir rutas largas.

## Actor principal

- **Usuario de terminal (Linux, macOS; soporte parcial en Windows)**: opera `goto` mediante la función de shell `goto()` (y los alias `cd="goto"`, `cdt="goto -t"`) instalados por `goto init` o invocando el binario directamente.
- **Limitación de plataforma**: `goto init` y `goto update-goto` no están soportados en Windows (`runtime.GOOS == "windows"`).

## Comandos y flujos de uso

Todos los comandos aceptan la bandera persistente `-t` / `--temporal` para operar sobre el almacén temporal de sesión en lugar del persistente.

| Comando | Alias | Propósito | Salida / Código |
| --- | --- | --- | --- |
| `goto <arg>` | *(raíz)* | Resuelve índice, abreviatura o ruta a un directorio absoluto. Banderas: `-d`/`--only-directory`, `-q`/`--quotes`, `-s`/`--spaces`. | Ruta + exit `2` (o exit `0` con `-q`/`-s`) |
| `goto add-path <path> <abbv>` | `add`, `create-path`, `create` | Agrega una nueva entrada validada al almacén. | Silencioso + exit `0` |
| `goto list-path` | `list` | Lista las entradas con formato `<idx> - "<path>" - <abbv>`. Bandera `-R`/`--reverse` para orden inverso. | Listado + exit `0` |
| `goto search-path` | `search`, `find-path`, `find` | Busca una entrada por `-p`/`--path` o `-a`/`--abbv` (exactamente una bandera identificadora). | `<idx> - "<path>" - <abbv>` + exit `0` |
| `goto delete-path` | `del`, `delete`, `remove-path`, `rem`, `remove` | Elimina una entrada por `-p`/`--path`, `-a`/`--abbv` o `-i`/`--indx` (exactamente una bandera identificadora). | `The path <path> (<abbv>) was deleted` + exit `0` |
| `goto update-path [mode]` | `upd`, `update`, `modify-path`, `mod` | Actualiza ruta, abreviatura o intercambia índice según uno de los 9 modos (`-m`/`--modes` o argumento posicional) y `-n`/`--new`. `--modes show`/`list` imprime todos los modos. | Silencioso + exit `0` |
| `goto valid-paths` | `valid`, `check-paths`, `check` | Valida que cada ruta exista como directorio, que cada abreviatura sea válida y que no existan duplicados. | `All paths are valid <3` + exit `0` |
| `goto backup` | — | Exporta el almacén actual a `-o`/`--output` (por defecto `<configDir>/goto-paths.json.backup`). Falla si el archivo destino ya existe. | `Backup complete from <src>` + exit `0` |
| `goto restore` | — | Restaura el almacén desde `-i`/`--input` (por defecto `<configDir>/goto-paths.json.backup`). | `Restore complete in <dst>` + exit `0` |
| `goto init` | — | Crea `<configDir>`, copia el binario a `<configDir>/goto.bin`, genera `alias.sh`, configura el bloque centinela en el RC de la shell y genera scripts de autocompletado (`bash`, `zsh`, `fish`). Bandera `--no-cd-alias` para omitir `alias cd="goto"`. | Mensajes de progreso vía `Notifier` + exit `0` |
| `goto update-goto` | — | Consulta el último release en GitHub (`Joacohbc/goto`), verifica versión semver, descarga el binario para `GOOS/GOARCH`, valida checksum `sha256:` y reemplaza el ejecutable actual. | Mensajes de progreso vía `Notifier` + exit `0` |
| `goto version` | — | Imprime `Goto version is: <VersionGoto>`. | Versión + exit `0` |

## Autocompletado de shell

- Al completar el argumento posicional de `goto`: si el prefijo comienza con `.`, `/`, `~` o contiene `/`, sugiere solo directorios (`ShellCompDirectiveFilterDirs`); en caso contrario, sugiere las abreviaturas guardadas (con su ruta como descripción) junto con los subdirectorios no ocultos del directorio actual.
- Las banderas `-a`/`--abbv` completan abreviaturas registradas (`CompleteAbbreviationFlag`) y `-p`/`--path` completan directorios (`CompleteDirectoryFlag`).
- `update-path` completa los 9 modos (formas larga y corta) y filtra directorios para `-n`/`--new` cuando el modo actualiza una ruta (`pp`, `ap`, `ip` y sus formas largas).

## Relación con otros documentos

- Reglas exactas de validación, precedencia y los 9 modos de actualización: [domain-model.md](domain-model.md).
- Integración con la shell y protocolo de salida `2`: [architecture.md](architecture.md).
