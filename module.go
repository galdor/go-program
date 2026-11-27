package program

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"runtime"
)

func ModuleDirectoryPath() (string, error) {
	const refFilePath = "go.mod"

	// Skip one call frame, i.e. the one associated with this very function,
	// since we want to locate the module of the calling function.
	_, filePath, _, _ := runtime.Caller(1)

	dirPath := path.Dir(filePath)

	for dirPath != "/" {
		filePath := path.Join(dirPath, refFilePath)

		_, err := os.Stat(filePath)
		if err == nil {
			return dirPath, nil
		}

		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				dirPath = path.Join(dirPath, "..")
				continue
			}

			return "", fmt.Errorf("cannot stat %q: %v", filePath, err)
		}

		break
	}

	return "", fmt.Errorf("%q not found in parent directories", refFilePath)
}
