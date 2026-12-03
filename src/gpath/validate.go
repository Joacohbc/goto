package gpath

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

func expandHomePrefix(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, "~"+string(filepath.Separator)) {
		return path, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("can't resolve home directory: %w", err)
	}

	if path == "~" {
		return home, nil
	}
	return filepath.Join(home, path[2:]), nil
}

func ValidPathVar(path *string) error {
	trimmed := strings.TrimSpace(*path)
	if len(trimmed) < 1 {
		return fmt.Errorf("the Path can't be empty or be blank space")
	}

	expanded, err := expandHomePrefix(trimmed)
	if err != nil {
		return err
	}

	validPath := filepath.Clean(expanded)

	info, err := os.Stat(validPath)
	if os.IsNotExist(err) {
		return fmt.Errorf("the Path \"%s\" do not exist", validPath)
	}
	if err != nil {
		return fmt.Errorf("error to get info of \"%s\": %w", validPath, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("the Path \"%s\" is not a directory", validPath)
	}

	if !filepath.IsAbs(validPath) {
		absPath, err := filepath.Abs(validPath)
		if err != nil {
			return fmt.Errorf("can't get the absolute path: %w", err)
		}
		validPath = filepath.Clean(absPath)
	}

	*path = validPath
	return nil
}

func ValidPath(path string) (string, error) {
	err := ValidPathVar(&path)
	return path, err
}

func ValidAbbreviationVar(abbv *string) error {
	validAbbv := strings.TrimSpace(*abbv)
	if len(validAbbv) < 1 {
		return fmt.Errorf("the Abbreviation can't be empty or be blank space")
	}

	if strings.ContainsFunc(validAbbv, unicode.IsSpace) {
		return fmt.Errorf("the Abbreviation can't contain any space")
	}

	if _, err := strconv.Atoi(validAbbv); err == nil {
		return fmt.Errorf("the Abbreviation can't be a number")
	}

	*abbv = validAbbv
	return nil
}

func ValidAbbreviation(abbv string) (string, error) {
	err := ValidAbbreviationVar(&abbv)
	return abbv, err
}

func IsValidIndex(length int, index string) error {
	indx, err := strconv.Atoi(index)
	if err != nil {
		return fmt.Errorf("the Index must be a number")
	}

	if indx < 0 || indx >= length {
		if length == 0 {
			return fmt.Errorf("the Index %s is invalid (the list is empty), check config file", index)
		}
		return fmt.Errorf("the Index %s is invalid (should be: 0-%d), check config file", index, length-1)
	}

	return nil
}

func CheckRepeatedItems(gpaths []GotoPath) error {
	if len(gpaths) == 0 {
		return fmt.Errorf("the config file is empty")
	}

	pathMap := make(map[string]int, len(gpaths))
	abbrMap := make(map[string]int, len(gpaths))

	for i, gp := range gpaths {
		if _, exists := pathMap[gp.Path]; exists {
			return fmt.Errorf("the path: \"%v\" already exists", gp.Path)
		}
		pathMap[gp.Path] = i

		if idx, exists := abbrMap[gp.Abbreviation]; exists {
			return fmt.Errorf("the Path: \"%v\"(index %v) have the same Abbreviation that \"%v\"(index %v)", gp.Path, i, gpaths[idx].Path, idx)
		}
		abbrMap[gp.Abbreviation] = i
	}

	return nil
}
