package gpath

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bytedance/sonic"
)

func createDefaultGotoPathsFile(gotoPathsFile string) ([]GotoPath, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	return []GotoPath{
		{Path: home, Abbreviation: "h"},
		{Path: filepath.Dir(gotoPathsFile), Abbreviation: "config"},
	}, nil
}

func CreateGotoPathsFile(gotoPathsFile string) error {
	if _, err := os.Stat(gotoPathsFile); err == nil {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(gotoPathsFile), 0755); err != nil {
		return err
	}

	gpaths, err := createDefaultGotoPathsFile(gotoPathsFile)
	if err != nil {
		return err
	}

	return SaveGPathsFile(gpaths, gotoPathsFile)
}

func writeEncodedGPaths(file *os.File, gpaths []GotoPath) error {
	writer := bufio.NewWriter(file)
	enc := sonic.ConfigDefault.NewEncoder(writer)
	enc.SetIndent("", "\t")
	if err := enc.Encode(gpaths); err != nil {
		return err
	}
	if err := writer.Flush(); err != nil {
		return err
	}
	return file.Sync()
}

func SaveGPathsFile(gpaths []GotoPath, gotoPathsFile string) error {
	if err := CheckRepeatedItems(gpaths); err != nil {
		return err
	}

	dir := filepath.Dir(gotoPathsFile)
	tmpFile, err := os.CreateTemp(dir, ".goto-paths-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()

	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := writeEncodedGPaths(tmpFile, gpaths); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, gotoPathsFile); err != nil {
		return err
	}

	cleanup = false
	return nil
}

func SaveGPathsFileExclusive(gpaths []GotoPath, outputPath string) error {
	if err := CheckRepeatedItems(gpaths); err != nil {
		return err
	}

	file, err := os.OpenFile(outputPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("the file \"%s\" already exists", outputPath)
		}
		return err
	}

	if err := writeEncodedGPaths(file, gpaths); err != nil {
		_ = file.Close()
		_ = os.Remove(outputPath)
		return err
	}

	if err := file.Close(); err != nil {
		_ = os.Remove(outputPath)
		return err
	}

	return nil
}

func LoadGPathsFile(gpaths *[]GotoPath, gotoPathsFile string) error {
	file, err := os.Open(gotoPathsFile)
	if err != nil {
		return fmt.Errorf("error reading config file: %w", err)
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	dec := sonic.ConfigFastest.NewDecoder(reader)
	if err := dec.Decode(gpaths); err != nil {
		return fmt.Errorf("error parsing config file: %w", err)
	}

	return CheckRepeatedItems(*gpaths)
}
