// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package tmpfile

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
)

type Manager struct {
	dirPath  string
	pathMap  map[any]string
	oldPaths []string
}

const (
	dirNamePrefix = "spreadsheet"
	randLetters   = "abcdefghijklmnopqrstuvwxyz"
	randLength    = 8
)

func NewManager() *Manager {
	dirPath := filepath.Join(os.TempDir(), fmt.Sprintf("%s_%s", dirNamePrefix, randomString()))
	return &Manager{dirPath: dirPath, pathMap: map[any]string{}}
}

func (manager *Manager) NewFile() (*os.File, error) {
	if err := os.MkdirAll(manager.dirPath, 0755); err != nil {
		return nil, err
	}

	return os.CreateTemp(manager.dirPath, "*")
}

func (manager *Manager) Get(key any) string {
	return manager.pathMap[key]
}

func (manager *Manager) Set(key any, path string) {
	if oldPath, ok := manager.pathMap[key]; ok {
		manager.oldPaths = append(manager.oldPaths, oldPath)
	}

	manager.pathMap[key] = path
	manager.clean()
}

func (manager *Manager) CleanAll() {
	os.RemoveAll(manager.dirPath)
}

func (manager *Manager) clean() {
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

func randomString() string {
	b := make([]byte, randLength)
	for i := 0; i < randLength; i++ {
		n := rand.Intn(len(randLetters))
		b[i] = randLetters[n]
	}

	return string(b)
}
