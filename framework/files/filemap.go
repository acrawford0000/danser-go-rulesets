package files

import (
	"os"
	"path/filepath"
	"strings"
)

type FileMap struct {
	path      string
	pathCache map[string]string
}

// NewNamedFileMap maps original filenames to their absolute storage paths.
func NewNamedFileMap(paths map[string]string) *FileMap {
	names := make(map[string]string, len(paths))
	for name, path := range paths {
		names[strings.ToLower(strings.ReplaceAll(filepath.Clean(name), "\\", "/"))] = path
	}
	return &FileMap{pathCache: names}
}

func NewFileMap(path string) (*FileMap, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, err
	}

	fPath := strings.ReplaceAll(path, "\\", "/")
	if !strings.HasSuffix(fPath, "/") {
		fPath += "/"
	}

	fileMap := &FileMap{
		path:      fPath,
		pathCache: make(map[string]string),
	}

	results, _ := SearchFiles(fPath, "*", -1)

	for _, result := range results {
		fixedPath := strings.TrimPrefix(strings.ReplaceAll(result, "\\", "/"), fPath)
		fileMap.pathCache[strings.ToLower(fixedPath)] = fixedPath
	}

	return fileMap, nil
}

func (f *FileMap) GetFile(path string) (string, error) {
	sPath := strings.ToLower(f.path)
	fPath := strings.TrimPrefix(strings.ReplaceAll(strings.ToLower(path), "\\", "/"), sPath)

	if resolved, ok := f.pathCache[fPath]; ok {
		if filepath.IsAbs(resolved) {
			return resolved, nil
		}
		return filepath.Join(f.path, resolved), nil
	}

	return "", os.ErrNotExist
}

func (f *FileMap) GetMap() map[string]string {
	retMap := make(map[string]string)

	for k, v := range f.pathCache {
		if filepath.IsAbs(v) {
			retMap[k] = v
		} else {
			retMap[k] = filepath.Join(f.path, v)
		}
	}

	return retMap
}
