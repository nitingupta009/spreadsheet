// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package tmpfile

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewManager(t *testing.T) {
	m1 := NewManager()
	m2 := NewManager()
	assert.NotEqual(t, m1.dirPath, m2.dirPath)
}

func TestManagerUsage(t *testing.T) {
	manager := NewManager()
	manager.oldPaths = append(manager.oldPaths, "old_path")

	f, err := manager.NewFile()
	assert.Nil(t, err)
	assert.DirExists(t, manager.dirPath)
	assert.FileExists(t, f.Name())
	assert.Nil(t, f.Close())

	manager.Set(0, f.Name())
	assert.Equal(t, f.Name(), manager.Get(0))
	assert.Empty(t, manager.oldPaths)

	f2, err := manager.NewFile()
	assert.Nil(t, err)
	assert.FileExists(t, f2.Name())
	assert.Nil(t, f2.Close())

	manager.Set(0, f2.Name())
	assert.Equal(t, f2.Name(), manager.Get(0))
	assert.NoFileExists(t, f.Name())
	assert.Empty(t, manager.oldPaths)

	manager.CleanAll()
	assert.NoDirExists(t, manager.dirPath)
}
