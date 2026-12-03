# Entorno de desarrollo, instalación y CI/CD

## Compilación local

```bash
# Compilar binario local inyectando versión
go build -ldflags="-X 'goto/src/cmd.VersionGoto=dev'" -o ./goto src/main.go

# Compilar todos los paquetes para verificar errores de compilación
go build -v ./src/...
```

### Scripts incluidos en el repositorio

| Script | Propósito | Nota importante |
| --- | --- | --- |
| `./check-coverage.sh [--sort]` | Ejecuta las pruebas unitarias y E2E (`./src/... ./tests`) generando `coverage.out`, excluye `src/cmd/` y muestra cobertura por función y total. | Usa `set -euo pipefail`, falla inmediatamente si `go test` falla y sobrescribe `test_results.log` (ignorado en `.gitignore`). |
| `./build.sh [version]` | Compila `goto.bin` con `VersionGoto` y lo mueve a `~/.config/goto/goto.bin`. | Usa `src/*.go` y asume que `~/.config/goto/` ya existe. |
| `./build-for-testing.sh` | Compila `./goto` (`1.1.0-testing`), ejecuta `./uninstall.sh`, copia el binario a `~/.local/bin/goto` y corre `goto init`. | **Destructivo en el host**: modifica `~/.local/bin/goto` y el RC de la shell local. |
| `./install.sh` | Descarga el último release desde GitHub (`linux`/`darwin`, `amd64`/`arm64`) en `~/.local/bin/goto` y ejecuta `goto init`. | Usado por usuarios finales vía `curl \| bash`. |
| `./uninstall.sh` | Elimina `~/.local/bin/goto`, remueve bloques centinela `# >>> goto initialize >>>` (y alias legados) de los RC de shell, elimina autocompletado de Fish y pregunta si borrar `~/.config/goto`. | Interactivo al preguntar por `~/.config/goto`. |

## Instalación manual

Para instalar Goto manualmente desde el código fuente sin usar `install.sh`:

1. **Clonar y compilar** el binario (requiere Go 1.27):
   ```bash
   git clone https://github.com/Joacohbc/goto.git
   cd goto
   go build -ldflags="-X 'goto/src/cmd.VersionGoto=manual'" -o ~/.local/bin/goto src/main.go
   chmod +x ~/.local/bin/goto
   ```
2. **Inicializar la configuración y la shell**:
   ```bash
   ~/.local/bin/goto init
   ```
   Este comando crea `~/.config/goto/`, copia el binario a `~/.config/goto/goto.bin`, genera `~/.config/goto/alias.sh` y los archivos de autocompletado (`completion.bash`, `completion.zsh`, `completion.fish`), e inserta el bloque centinela en tu archivo RC (`~/.bashrc`, `~/.zshrc`, etc.).
3. **Activar en la sesión actual**:
   ```bash
   source ~/.bashrc   # o ~/.zshrc, según tu shell
   ```

> Para entender cómo `alias.sh` intercepta el código de salida `2` para ejecutar `cd` en la shell padre, consulta [architecture.md — Protocolo de integración con la shell](architecture.md#protocolo-de-integración-con-la-shell-exit-code-2).

## Pipelines de CI/CD (`.github/workflows/`)

- **Release (`.github/workflows/release.yml`)**:
  - Se ejecuta en push a `main` y tags `v*`, y en PRs hacia `main` que toquen `src/**`, `tests/**`, `go.mod` o `go.sum`.
  - Define `permissions: contents: read` a nivel de workflow (los PRs nunca reciben permisos de escritura) y otorga `contents: write` únicamente al job `release`.
  - Pipeline en tres etapas secuenciales:
    1. `test`: ejecuta `go vet ./...` y `go test -v ./src/... ./tests` usando la versión de Go declarada en `go.mod`.
    2. `build` (`needs: test`): compila binarios en matriz para 5 objetivos (`linux/amd64`, `linux/arm64`, `windows/amd64` `.exe`, `darwin/amd64`, `darwin/arm64`), inyectando `VersionGoto=${github.ref_name}` en tags `v*`, y sube cada binario con `actions/upload-artifact@v4`.
    3. `release` (`needs: build`, solo en tags `v*`): descarga todos los artefactos con `actions/download-artifact@v4` (`merge-multiple: true`) y publica el release en GitHub mediante una única llamada a `softprops/action-gh-release@v2` (evitando condiciones de carrera entre los jobs de la matriz).
- **Calidad y cobertura (`.github/workflows/sonarqube-golang.yml`)**:
  - Se ejecuta en push/PR a `main` que modifiquen `src/**`, `tests/**`, `go.mod`, `go.sum` o `sonar-project.properties`.
  - Usa `go-version-file: 'go.mod'`, ejecuta `go vet ./...`, `go build -v ./src/...`, corre `go test -v -coverpkg=./src/... -coverprofile=coverage.out ./src/... ./tests` y envía el reporte a SonarQube Cloud (cuando `SONAR_TOKEN` está definido).
  - `sonar-project.properties` excluye `**/*_test.go` del análisis fuente y `src/cmd/**` de la cobertura.
