package core

import (
	"goto/src/gpath"
	"goto/src/utils"
)

func BackupGPaths(outputPath string, useTemporal bool) error {
	gpaths, err := utils.LoadGPaths(useTemporal)
	if err != nil {
		return err
	}

	return gpath.SaveGPathsFileExclusive(gpaths, outputPath)
}
