package core

import (
	"fmt"
	"goto/src/gpath"
	"goto/src/utils"
	"os"
)

func RestoreGPaths(inputPath string, useTemporal bool) error {
	info, err := os.Stat(inputPath)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return fmt.Errorf("the input can't be a directory")
	}

	var gpaths []gpath.GotoPath
	if err := gpath.LoadGPathsFile(&gpaths, inputPath); err != nil {
		return fmt.Errorf("cant load the backup of config file: %w", err)
	}

	for i := range gpaths {
		if err := gpaths[i].Valid(); err != nil {
			return fmt.Errorf("invalid entry at index %d (%q): %w", i, gpaths[i].Abbreviation, err)
		}
	}

	return utils.UpdateGPaths(useTemporal, gpaths)
}
