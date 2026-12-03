//go:build windows

package utils

import "os"

func verifyDirOwnership(_ os.FileInfo, _ string) error {
	return nil
}
