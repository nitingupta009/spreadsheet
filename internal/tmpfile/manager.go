package tmpfile

import (
	"os"
	"path/filepath"
)

type Manager struct {
	dirPath  string
	pathMap  map[string]string
	oldPaths []string
}

const dirName = "spreadsheet_tmpfiles"

func NewManager() *Manager {
	dirPath := filepath.Join(os.TempDir(), dirName)
	return &Manager{dirPath: dirPath, pathMap: map[string]string{}}
}

func (manager *Manager) NewFile(key string) (*os.File, error) {
	f, err := os.CreateTemp(manager.dirPath, "*")
	if err != nil {
		return f, err
	}

	if path, ok := manager.pathMap[key]; ok {
		manager.oldPaths = append(manager.oldPaths, path)
	}

	manager.pathMap[key] = f.Name()
	return f, nil
}

func (manager *Manager) Clean() {
	var oldPaths []string
	for _, path := range manager.oldPaths {
		if err := os.Remove(path); err != nil {
			oldPaths = append(oldPaths, path)
		}
	}

	manager.oldPaths = oldPaths
}

func (manager *Manager) CleanAll() {
	os.RemoveAll(manager.dirPath)
}
