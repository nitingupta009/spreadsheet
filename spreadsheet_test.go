package spreadsheet

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSpreadsheetNew(t *testing.T) {
	spr, err := New()
	assert.Nil(t, err)

	f, err := os.CreateTemp(".", "*.xlsx")
	assert.Nil(t, err)

	defer os.Remove(f.Name())

	assert.Nil(t, spr.WriteTo(f))
	assert.Nil(t, f.Close())
	assert.Nil(t, spr.Close())

	spr, err = Open(f.Name())
	assert.Nil(t, err)
	assert.Nil(t, spr.Close())
}
