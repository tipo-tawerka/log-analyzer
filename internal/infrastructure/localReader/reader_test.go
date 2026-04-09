package localReader

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tipo-tawerka/log-analyzer/internal/domain/types"
)

func TestLocalReader_New_ValidFile(t *testing.T) {
	t.Parallel()
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")
	err := os.WriteFile(tmpFile, []byte("test content\n"), 0644)
	assert.NoError(t, err)

	lr := &LocalReader{}
	err = lr.New(tmpFile)
	assert.NoError(t, err)
	_ = lr.Close()
}

func TestLocalReader_New_NonExistentFile(t *testing.T) {
	t.Parallel()
	lr := &LocalReader{}
	err := lr.New("/non/existent/file.log")
	assert.ErrorIs(t, err, types.ErrInvalidFileFormat)
}

func TestLocalReader_ReadLine(t *testing.T) {
	t.Parallel()
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.log")
	err := os.WriteFile(tmpFile, []byte("line1\nline2\n"), 0644)
	assert.NoError(t, err)

	lr := &LocalReader{}
	err = lr.New(tmpFile)
	assert.NoError(t, err)

	line, err := lr.ReadLine()
	assert.NoError(t, err)
	assert.Equal(t, "line1\n", line)
	_ = lr.Close()
}

func TestLocalReader_GetFiles(t *testing.T) {
	t.Parallel()
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "access.log")
	err := os.WriteFile(tmpFile, []byte("test"), 0644)
	assert.NoError(t, err)

	lr := &LocalReader{}
	err = lr.New(tmpFile)
	assert.NoError(t, err)

	files := lr.GetFiles()
	assert.Equal(t, []string{"access.log"}, files)
	_ = lr.Close()
}

func TestLocalReader_isAllowedType(t *testing.T) {
	t.Parallel()
	lr := &LocalReader{}
	assert.True(t, lr.isAllowedType("test.log"))
	assert.True(t, lr.isAllowedType("test.txt"))
	assert.False(t, lr.isAllowedType("test.xml"))
	assert.False(t, lr.isAllowedType("test"))
}
