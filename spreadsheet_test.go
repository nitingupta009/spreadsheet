package spreadsheet

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSpreadsheetNew(t *testing.T) {
	f, err := os.CreateTemp(".", "*.xlsx")
	assert.Nil(t, err)

	defer os.Remove(f.Name())

	spr := New()
	assert.Nil(t, spr.WriteTo(f))
	assert.Nil(t, f.Close())
	assert.Nil(t, spr.Close())

	spr, err = Open(f.Name())
	assert.Nil(t, err)
	assert.Nil(t, spr.Close())
}
