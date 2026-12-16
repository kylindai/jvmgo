package classpath

import (
	"os"
	"path/filepath"
	"strings"
)

func newWildcardEntry(path string) CompositeEntry {
	baseDir := path[:len(path)-1] // remove the '*' at the end
	compositeEntry := []Entry{}
	filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() && path != baseDir {
			return filepath.SkipDir
		}
		if strings.HasSuffix(path, ".jar") || strings.HasSuffix(path, ".JAR") ||
			strings.HasSuffix(path, ".zip") || strings.HasSuffix(path, ".ZIP") {
			compositeEntry = append(compositeEntry, newZipEntry(path))
		}
		return nil
	})
	return compositeEntry
}


