package utils

import (
	"fmt"
	"goto/src/gpath"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
)

var (
	configDir           string
	gotoPathsFile       string
	tempGotoPathsFile   string
	gotoPathsFileBackup string
	initialized         bool
)

const (
	GOTO_FILE_DIR         = "goto"
	GOTO_FILE_NAME        = "goto-paths.json"
	TESTING_ENV_VAR       = "GOLANG_GOTO_APP_TESTING"
	TESTING_ENV_VAR_VALUE = "1"
	TESTING_FILE_DIR      = "goto-run-testing"
	TEMP_DIR_NAME         = "goto-cli"
	TESTING_TEMP_DIR_NAME = "goto-cli-testing"
)

func isTestingEnv() bool {
	return testing.Testing() || os.Getenv(TESTING_ENV_VAR) == TESTING_ENV_VAR_VALUE
}

func currentUID() string {
	if runtime.GOOS != "windows" {
		return strconv.Itoa(os.Getuid())
	}
	if u, err := user.Current(); err == nil && u.Uid != "" {
		return u.Uid
	}
	return "unknown"
}

func resolveConfigPaths() error {
	configPath, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("failed to get user config dir: %w", err)
	}

	configDir = filepath.Join(configPath, GOTO_FILE_DIR)
	if isTestingEnv() {
		configDir = filepath.Join(configDir, TESTING_FILE_DIR)
	}

	gotoPathsFile = filepath.Join(configDir, GOTO_FILE_NAME)
	gotoPathsFileBackup = filepath.Clean(gotoPathsFile + ".backup")
	return nil
}

func SetupConfigFile() error {
	if err := resolveConfigPaths(); err != nil {
		return err
	}

	if err := gpath.CreateGotoPathsFile(gotoPathsFile); err != nil {
		return fmt.Errorf("failed to create goto-paths file: %w", err)
	}

	tempPath, err := GetSecureTempFile()
	if err != nil {
		return fmt.Errorf("failed to get secure temp file: %w", err)
	}
	tempGotoPathsFile = tempPath

	if err := gpath.CreateGotoPathsFile(tempGotoPathsFile); err != nil {
		return fmt.Errorf("failed to create temp goto-paths file: %w", err)
	}

	initialized = true
	return nil
}

func ensureInitialized() error {
	if initialized {
		return nil
	}
	return SetupConfigFile()
}

func GetSecureTempFile() (string, error) {
	dirTempName := TEMP_DIR_NAME
	if isTestingEnv() {
		dirTempName = TESTING_TEMP_DIR_NAME
	}

	if runtimeDir := os.Getenv("XDG_RUNTIME_DIR"); runtimeDir != "" && filepath.IsAbs(runtimeDir) {
		dir := filepath.Join(runtimeDir, dirTempName)
		if path, err := createAndVerifySecureDir(dir); err == nil {
			return path, nil
		}
	}

	dir := filepath.Join(os.TempDir(), dirTempName+"-"+currentUID())
	return createAndVerifySecureDir(dir)
}

func createAndVerifySecureDir(dir string) (string, error) {
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return "", err
	}

	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}

	if !info.IsDir() {
		return "", fmt.Errorf("%s exists but is not a directory", dir)
	}

	if err := verifyDirOwnership(info, dir); err != nil {
		return "", err
	}

	if info.Mode().Perm() != 0700 {
		if err := os.Chmod(dir, 0700); err != nil {
			return "", fmt.Errorf("insecure permissions on %s and cannot fix: %w", dir, err)
		}
	}

	return filepath.Join(dir, GOTO_FILE_NAME), nil
}

func UpdateGPaths(useTemporal bool, gpaths []gpath.GotoPath) error {
	if err := ensureInitialized(); err != nil {
		return err
	}
	return gpath.SaveGPathsFile(gpaths, GetFilePath(useTemporal))
}

func LoadGPaths(useTemporal bool) ([]gpath.GotoPath, error) {
	if err := ensureInitialized(); err != nil {
		return nil, err
	}
	gpaths := &[]gpath.GotoPath{}
	err := gpath.LoadGPathsFile(gpaths, GetFilePath(useTemporal))
	return *gpaths, err
}

func GetFilePath(useTemporal bool) string {
	if !initialized {
		_ = SetupConfigFile()
	}
	if useTemporal {
		return tempGotoPathsFile
	}
	return gotoPathsFile
}

func GetDefaultBackupFilePath() string {
	if gotoPathsFileBackup == "" {
		_ = resolveConfigPaths()
	}
	return gotoPathsFileBackup
}

func GetConfigDir() string {
	if configDir == "" {
		_ = resolveConfigPaths()
	}
	return configDir
}
