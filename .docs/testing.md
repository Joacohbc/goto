# Estrategia de pruebas y cobertura

## Enfoque principal

Goto prioriza **pruebas end-to-end (E2E)** ubicadas en el directorio `tests/`, complementadas por pruebas unitarias de validación en `src/gpath/validate_test.go`.

## Comandos de ejecución

```bash
# Suite E2E completa + reporte de cobertura (excluyendo src/cmd/*)
./check-coverage.sh

# Igual, ordenado de menor a mayor cobertura por función
./check-coverage.sh --sort

# Ejecutar una prueba específica en tests/
go test -v ./tests -run TestAddPath

# Ejecutar pruebas unitarias dentro de src/
go test -v ./src/...
```

## Aislamiento del entorno de pruebas

Para garantizar que las pruebas nunca alteren el archivo real `~/.config/goto/goto-paths.json` del usuario:

1. `utils.SetupConfigFile()` ([src/utils/storage.go](file:///home/joaco/projects/goto/src/utils/storage.go)) detecta automáticamente `testing.Testing()` o la variable de entorno `GOLANG_GOTO_APP_TESTING=1` (`utils.TESTING_ENV_VAR`).
2. Cuando cualquiera de ambas está activa, redirige `configDir` a `<os.UserConfigDir()>/goto/goto-run-testing`.
3. En `tests/common_test.go`, cada prueba debe usar el helper `resetConfigFile(t, temporalDir)` y diferir su función de limpieza (`defer cleanup()`) para arrancar con un estado limpio (solo las 2 entradas por defecto: `h` y `config`).

## Helpers clave en `tests/common_test.go`

- **`resetConfigFile(t, temporalDir)`**: crea un `*cobra.Command` con la bandera `-t` configurada según `temporalDir`, elimina el directorio de configuración de pruebas, vuelve a ejecutar `utils.SetupConfigFile()` y devuelve una función `cleanup()`.
- **`captureOutput(f func()) string`**: redirige temporalmente `os.Stdout` a un `os.Pipe()` para asertar la salida exacta de los comandos en `src/cmd/`.
- **`RunExpectedExit(t, testName, envKey)`**: ejecuta el binario de pruebas en un subproceso (`exec.Command(os.Args[0], "-test.run="+testName)`) con `envKey=1` y `GOLANG_GOTO_APP_TESTING=1`, y verifica que el proceso termine con código de salida distinto de `0`. Es obligatorio para probar rutas de error que disparan `cobra.CheckErr` (`os.Exit(1)`), ya que `recover()` no puede interceptar `os.Exit`.

## Cobertura y exclusiones

- `check-coverage.sh` ejecuta `go test -v -coverpkg=./src/... -coverprofile=coverage.out ./tests` y filtra las líneas de `src/cmd/*` antes de calcular el porcentaje con `go tool cover -func=coverage.out`.
- Esta misma exclusión (`sonar.coverage.exclusions=src/cmd/*`) rige en `sonar-project.properties` y en `.github/workflows/sonarqube-golang.yml`.
- Toda corrección de error debe incluir una prueba que reproduzca el fallo antes del parche.
