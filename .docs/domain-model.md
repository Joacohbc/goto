# Modelo de dominio e invariantes

## Entidad principal: `gpath.GotoPath`

Definida en [src/gpath/gotoPath.go](file:///home/joaco/projects/goto/src/gpath/gotoPath.go):

```go
type GotoPath struct {
    Path         string `json:"path"`
    Abbreviation string `json:"abbreviation"`
}
```

- Formato de representación (`String()`): `"\"<Path>\" - <Abbreviation>"` (por ejemplo: `"/home/user" - h`).
- Se persiste como un arreglo JSON ordenado (`[]GotoPath`) donde la posición en el arreglo define el **índice** basado en `0`.

## Entradas iniciales por defecto

Cuando un archivo de rutas (`goto-paths.json`, persistente o temporal) no existe, `gpath.CreateGotoPathsFile` lo crea automáticamente con dos entradas:

| Índice | `Path` | `Abbreviation` |
| --- | --- | --- |
| `0` | `os.UserHomeDir()` | `h` |
| `1` | `filepath.Dir(gotoPathsFile)` | `config` |

## Invariantes de validación

1. **Ruta (`ValidPathVar` / `ValidPath`)** en [src/gpath/validate.go](file:///home/joaco/projects/goto/src/gpath/validate.go):
   - No puede ser vacía ni solo espacios en blanco (`strings.TrimSpace`).
   - Expande prefijos `~` / `~/` al directorio hogar del usuario (`os.UserHomeDir`).
   - Se limpia con `filepath.Clean`.
   - Debe existir en el sistema de archivos (`os.Stat`) y ser un directorio (`info.IsDir()`).
   - Se convierte a ruta absoluta limpia (`filepath.Abs` + `filepath.Clean`).
2. **Abreviatura (`ValidAbbreviationVar` / `ValidAbbreviation`)**:
   - Se recorta con `strings.TrimSpace` y no puede ser vacía.
   - No puede contener ningún carácter de espacio en blanco (`unicode.IsSpace`, incluidos espacios, tabulaciones, saltos de línea y espacios Unicode).
   - **No puede ser un número entero** (`strconv.Atoi` debe fallar), para evitar colisiones con el acceso por índice numérico.
3. **Índice (`IsValidIndex`)**:
   - Debe parsearse como entero (`strconv.Atoi`) y estar en el rango `[0, len(gpaths)-1]`.
   - Si la lista está vacía (`length == 0`), cualquier índice es inválido.
4. **Integridad global del almacén (`CheckRepeatedItems`)**:
   - **No se permite un almacén vacío**: `len(gpaths) == 0` devuelve `"the config file is empty"`. En consecuencia, `delete-path` falla si se intenta eliminar la última entrada restante.
   - **Unicidad de `Path`**: no pueden existir dos entradas con la misma ruta absoluta.
   - **Unicidad de `Abbreviation`**: no pueden existir dos entradas con la misma abreviatura.
   - Esta verificación se ejecuta obligatoriamente tanto en `LoadGPathsFile` como en `SaveGPathsFile` (y explícitamente en `DeletePath` y `ValidatePaths`).

## Reglas de resolución de navegación (`core.ResolvePath`)

Definida en [src/core/root.go](file:///home/joaco/projects/goto/src/core/root.go):

1. Si se pasó `-d`/`--only-directory`, **o** el primer argumento comienza con `.`, `/`, `~` o contiene `/` (`isExplicitPath == true`):
   - Se omite completamente el archivo de rutas y se valida directamente el directorio con `gpath.ValidPathVar`.
2. En caso contrario (`isExplicitPath == false`):
   - Se carga `goto-paths.json` (persistente o temporal según `-t`).
   - Se evalúa `gpath.GetPathFromIndexOrAbbreviation`:
     1. **Primero índice numérico**: si `IsValidIndex` es válido, retorna `gpaths[index].Path`.
     2. **Luego abreviatura**: busca coincidencia exacta con `gpath.Abbreviation`.
   - **Respaldo a directorio local**: solo si no coincide ni con un índice ni con una abreviatura, valida el argumento como directorio local mediante `gpath.ValidPathVar`.

> Consecuencia de negocio: los índices y abreviaturas tienen prioridad sobre directorios locales con el mismo nombre (por ejemplo, una carpeta llamada `h` o `0`). Para forzar la carpeta local se debe usar `goto -d <nombre>` o `goto ./<nombre>`.

## Matriz de los 9 modos de actualización (`core.UpdatePath`)

Definida en [src/core/update.go](file:///home/joaco/projects/goto/src/core/update.go). Cada modo combina `<identificador>-<campoDestino>` y exige `-n`/`--new`:

| Forma larga | Forma corta | Identificador | Campo modificado / Efecto |
| --- | --- | --- | --- |
| `path-path` | `pp` | `-p` (`Path`) | Reemplaza `Path` (validado como directorio) |
| `path-abbv` | `pa` | `-p` (`Path`) | Reemplaza `Abbreviation` (validada) |
| `path-indx` | `pi` | `-p` (`Path`) | Intercambia posición con el índice `-n` (`changeIndex`) |
| `abbv-path` | `ap` | `-a` (`Abbreviation`) | Reemplaza `Path` |
| `abbv-abbv` | `aa` | `-a` (`Abbreviation`) | Reemplaza `Abbreviation` |
| `abbv-indx` | `ai` | `-a` (`Abbreviation`) | Intercambia posición con el índice `-n` (`changeIndex`) |
| `indx-path` | `ip` | `-i` (`Index`) | Reemplaza `Path` en ese índice |
| `indx-abbv` | `ia` | `-i` (`Index`) | Reemplaza `Abbreviation` en ese índice |
| `indx-indx` | `ii` | `-i` (`Index`) | Intercambia posición entre índice `-i` e índice `-n` |

Al finalizar cualquiera de los 9 modos, `utils.UpdateGPaths` -> `gpath.SaveGPathsFile` ejecuta `CheckRepeatedItems`, impidiendo guardar rutas o abreviaturas duplicadas.

## Almacenamiento y respaldo

- **Persistente**: `<os.UserConfigDir()>/goto/goto-paths.json` (en pruebas: `<os.UserConfigDir()>/goto/goto-run-testing/goto-paths.json`).
- **Respaldo por defecto**: `<gotoPathsFile>.backup`. `BackupGPaths` usa apertura exclusiva (`O_CREATE|O_EXCL`) y falla si el archivo destino ya existe (nunca sobrescribe ni sigue symlinks rotos). `RestoreGPaths` rechaza directorios, carga mediante `gpath.LoadGPathsFile`, valida cada `GotoPath` con `Valid()` y guarda mediante `utils.UpdateGPaths`.
- **Temporal (`-t`)**: `<XDG_RUNTIME_DIR>/goto-cli/goto-paths.json` o respaldo `<os.TempDir()>/goto-cli-<uid>/goto-paths.json` (en pruebas: `goto-cli-testing` / `goto-cli-testing-<uid>`).
