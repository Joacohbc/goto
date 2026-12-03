# Glosario de dominio (`.docs/context.md`)

Lenguaje ubicuo de **Goto**. Utiliza estos nombres exactos en el código, en los mensajes y en la documentación.

| Término | Código | Definición |
| --- | --- | --- |
| **Ruta Goto (gpath)** | `gpath.GotoPath` (`Path`, `Abbreviation`) | Par persistido que asocia una ruta absoluta de directorio existente con una abreviatura única. |
| **Archivo de rutas persistente** | `utils.GOTO_FILE_NAME` (`goto-paths.json`) | Archivo JSON con el arreglo ordenado de `GotoPath` almacenado en `<UserConfigDir>/goto/goto-paths.json` (permisos `0600`). |
| **Archivo de rutas temporal** | `tempGotoPathsFile` (`-t` / `--temporal`) | Almacén JSON efímero aislado por usuario (`XDG_RUNTIME_DIR/goto-cli/goto-paths.json` o `<TempDir>/goto-cli-<uid>/goto-paths.json`) que se limpia al reiniciar el sistema. |
| **Abreviatura** | `Abbreviation` (`-a` / `--abbv`) | Identificador corto de texto para un directorio. Sin espacios, no vacío y nunca interpretable como número entero (`strconv.Atoi`). |
| **Índice** | `Index` (`-i` / `--indx`) | Posición entera basada en `0` dentro del arreglo en `goto-paths.json` (`0..len-1`). Tiene prioridad sobre abreviaturas al navegar. |
| **Ruta explícita** | `isExplicitPath` (`src/core/root.go`) | Argumento de navegación con `-d`/`--only-directory` o que comienza con `.`, `/`, `~` o contiene `/`. Omite la búsqueda por índice/abreviatura y valida directamente como directorio. |
| **Protocolo de código de salida 2** | `os.Exit(2)` en `runRoot` + `alias.sh` | Convención entre el binario Go y la función de shell `goto()`: salir con `2` indica que `stdout` contiene un directorio destino al que la shell debe ejecutar `cd`. |
| **Bloque centinela de shell** | `# >>> goto initialize >>>` / `# <<< goto initialize <<<` | Delimitadores gestionados por `goto init` y `uninstall.sh` en el archivo RC de la shell para inyectar o actualizar `source <configDir>/alias.sh` de forma idempotente. |
| **Modo de actualización** | `modes` (`path-path`/`pp` … `indx-indx`/`ii`) | Par `<identificador>-<campoDestino>` (9 combinaciones, forma larga o abreviada de 2 letras) que define cómo `update-path` localiza y modifica o intercambia una entrada. |
| **Intercambio de índice** | `changeIndex(inx1, inx2)` | Operación de actualización en los modos `*-indx` (`pi`, `ai`, `ii`) que permuta las posiciones de dos entradas en el arreglo. |
| **Notificador** | `core.Notifier` / `core.MessageHandler` | Canal tipado (`Info`, `Success`, `Warning`, `Alert`) mediante el cual `src/core/` envía mensajes de progreso a `src/cmd/` sin imprimir directamente. |
| **Respaldo (Backup)** | `goto-paths.json.backup` (`BackupGPaths` / `RestoreGPaths`) | Copia JSON de `goto-paths.json`. `backup` nunca sobrescribe un archivo existente; `restore` valida el JSON y las invariantes de unicidad antes de guardar. |
| **Entorno de pruebas aislado** | `GOLANG_GOTO_APP_TESTING=1` / `goto-run-testing` | Subdirectorio de configuración usado automáticamente cuando `testing.Testing()` es verdadero o la variable de entorno está activa, evitando alterar los datos reales del usuario. |
