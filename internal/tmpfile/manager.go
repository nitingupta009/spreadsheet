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

const defaultDirName = "tmp_manager"

func NewManager(dirName string) *Manager {
	if dirName == "" {
		dirName = defaultDirName
	}

	dirPath := filepath.Join(os.TempDir(), dirName)
	return &Manager{dirPath: dirPath, pathMap: map[string]string{}}
}

func (manager *Manager) NewFile() (*os.File, error) {
	if err := os.MkdirAll(manager.dirPath, 0755); err != nil {
		return nil, err
	}

	return os.CreateTemp(manager.dirPath, "*")
}

func (manager *Manager) Set(key string, path string) {
	if oldPath, ok := manager.pathMap[key]; ok {
		manager.oldPaths = append(manager.oldPaths, oldPath)
	}

	manager.pathMap[key] = path
	manager.Clean()
}

func (manager *Manager) Clean() {
	var oldPaths []string
	for _, oldPath := range manager.oldPaths {
		if _, err := os.Stat(oldPath); err == nil {
			if err := os.Remove(oldPath); err != nil {
				oldPaths = append(oldPaths, oldPath)
			}
		}
	}

	manager.oldPaths = oldPaths
}

func (manager *Manager) CleanAll() {
	os.RemoveAll(manager.dirPath)
}
