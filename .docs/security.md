# Seguridad y endurecimiento

Aunque **Goto** es una herramienta CLI local sin servicios de red expuestos, opera sobre el sistema de archivos, archivos RC de la shell y descargas de binarios ejecutables. Sus contratos de seguridad son obligatorios.

## 1. Permisos y atomicidad de archivos de configuración

- `gpath.SaveGPathsFile` ([src/gpath/store.go](file:///home/joaco/projects/goto/src/gpath/store.go)) escribe `goto-paths.json` de forma **atómica**: crea un archivo temporal en el mismo directorio (`os.CreateTemp`, permisos **`0600`**), ejecuta `Flush()`, `Sync()`, `Close()` y reemplaza el archivo destino mediante `os.Rename`, evitando truncamiento o corrupción ante fallos intermedios.
- Los respaldos generados por `BackupGPaths` utilizan `gpath.SaveGPathsFileExclusive` (`os.O_WRONLY|os.O_CREATE|os.O_EXCL`, permisos `0600`), rechazando de forma atómica archivos existentes y enlaces simbólicos rotos sin ventanas TOCTOU.
- `RestoreGPaths` delega la lectura en `gpath.LoadGPathsFile` y valida cada entrada con `g.Valid()` antes de sobrescribir el almacén.

## 2. Almacén temporal seguro contra ataques de enlaces simbólicos

Definido en `utils.GetSecureTempFile` y `createAndVerifySecureDir` ([src/utils/storage.go](file:///home/joaco/projects/goto/src/utils/storage.go)):

1. Prioriza `XDG_RUNTIME_DIR` (solo si es una ruta absoluta) creando `<XDG_RUNTIME_DIR>/goto-cli` (en pruebas: `goto-cli-testing`).
2. Si `XDG_RUNTIME_DIR` no está disponible, utiliza un directorio por usuario `<os.TempDir()>/goto-cli-<uid>` usando `os.Getuid()` en sistemas Unix (en pruebas: `goto-cli-testing-<uid>`).
3. Crea el directorio de forma atómica con `os.Mkdir(dir, 0700)`.
4. **Verificación anti-symlink y propiedad**: inspecciona el directorio con **`os.Lstat(dir)`** (nunca `os.Stat`) para garantizar que no es un enlace simbólico, que es un directorio (`info.IsDir()`) y que pertenece al UID del usuario actual (`stat.Uid == uint32(os.Getuid())` en Unix).
5. **Verificación de permisos**: exige `info.Mode().Perm() == 0700`; si difiere, intenta corregirlo con `os.Chmod(dir, 0700)` y falla si no puede garantizarlo.

## 3. Integridad en auto-actualización (`goto update-goto`)

Definido en [src/core/self_update.go](file:///home/joaco/projects/goto/src/core/self_update.go):

- Consulta únicamente `https://api.github.com/repos/Joacohbc/goto/releases/latest` (HTTPS) mediante un `*http.Client` con timeout acotado (`30s` para la API, `2m` para descargas) y limita la lectura de la respuesta de la API con `io.LimitReader` (`1 MiB`).
- Selecciona el binario exacto `goto-<goos>-<goarch>` (o `.exe`) y verifica que la versión remota sea estrictamente superior (`IsNewerVersion`), respetando precedencia SemVer para etiquetas de pre-lanzamiento (`-rc`, `-testing`) y metadatos de compilación (`+build`).
- Exige el esquema **`https://`** en la URL de descarga del binario antes de realizar la petición o crear archivos locales.
- Resuelve enlaces simbólicos del ejecutable actual con `filepath.EvalSymlinks(currentExe)` y descarga el nuevo binario en un archivo temporal privado en el **mismo directorio** mediante `os.CreateTemp(filepath.Dir(currentExe), ".goto-update-*")` (modo inicial `0600`), limpiándolo siempre con `defer os.Remove(tmpFilePath)` si algo falla.
- **Verificación de checksum**: cuando el asset de GitHub expone `digest`, exige el prefijo `sha256:` y compara el hash SHA-256 calculado en streaming contra el esperado (`VerifyDigest`). Cualquier formato desconocido o discrepancia aborta la actualización antes de tocar el binario instalado. Si el `digest` está vacío, emite una advertencia explícita mediante `notifier.Warning(...)`.
- Aplica permisos `0700` al archivo temporal verificando el error de `os.Chmod` y reemplaza el ejecutable de forma atómica con `os.Rename(tmpFilePath, currentExe)` (sin eliminar previamente el binario existente).

## 4. Integración segura con la shell

- `alias.sh` usa el protocolo de código de salida `2` en lugar de `eval`, pasando argumentos y salida entre comillas (`"$GOTO_FILE" "$@"`, `_goto_cd -- "$OUTPUT"`, usando `builtin cd` en Zsh y `command cd` en Bash/POSIX) para manejar rutas con espacios sin ejecutar código arbitrario ni caer en recursión de alias.
- `alias.sh` usa expansiones seguras bajo `set -u` (`${VAR:-}`), solo imprime `Go to: $OUTPUT` cuando `stdout` es un TTY (`[ -t 1 ]`) y solo habilita `alias cd="goto"` en terminales interactivas humanas (excluyendo shells sin TTY, CI y agentes de código, además del opt-out `GOTO_NO_CD_ALIAS=1` y la bandera `goto init --no-cd-alias`).
- `configureShell` ([src/core/init.go](file:///home/joaco/projects/goto/src/core/init.go)) y `uninstall.sh` acotan sus ediciones a los delimitadores `# >>> goto initialize >>>` y `# <<< goto initialize <<<`, preservando los permisos originales del archivo RC y escapando las rutas con comillas simples (`shellQuote`).
- `install.sh`, `uninstall.sh` y `build.sh` usan `set -euo pipefail`, comillas dobles en expansiones de variables y `install.sh` descarga con `curl -fsSL` verificando el digest `sha256:` cuando el release lo expone.
