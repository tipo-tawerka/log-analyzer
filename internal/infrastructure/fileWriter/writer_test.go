package fileWriter

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFileWriter_Write_Success(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test_output.txt")

	testData := []byte("Test data for file writing")
	writer := &FileWriter{}

	err := writer.Write(testData, testFile)

	assert.NoError(t, err)

	assert.FileExists(t, testFile)

	content, err := os.ReadFile(testFile)
	assert.NoError(t, err)
	assert.Equal(t, testData, content)
}

func TestFileWriter_Write_FileAlreadyExists(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "existing_file.txt")

	err := os.WriteFile(testFile, []byte("existing content"), 0644)
	assert.NoError(t, err)

	testData := []byte("New test data")
	writer := &FileWriter{}

	err = writer.Write(testData, testFile)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "файл уже существует")

	content, err := os.ReadFile(testFile)
	assert.NoError(t, err)
	assert.Equal(t, []byte("existing content"), content)
}

func TestFileWriter_Write_InvalidDirectory(t *testing.T) {
	invalidPath := "/root/nonexistent/test_file.txt"

	testData := []byte("Test data")
	writer := &FileWriter{}

	err := writer.Write(testData, invalidPath)

	assert.Error(t, err)
}

func TestFileWriter_Write_EmptyData(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "empty_file.txt")

	testData := []byte("")
	writer := &FileWriter{}

	err := writer.Write(testData, testFile)

	assert.NoError(t, err)

	assert.FileExists(t, testFile)

	info, err := os.Stat(testFile)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), info.Size())
}

func TestFileWriter_Write_LargeData(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "large_file.txt")

	largeData := make([]byte, 1024*1024)
	for i := range largeData {
		largeData[i] = byte(i % 256)
	}

	writer := &FileWriter{}

	err := writer.Write(largeData, testFile)

	assert.NoError(t, err)

	info, err := os.Stat(testFile)
	assert.NoError(t, err)
	assert.Equal(t, int64(len(largeData)), info.Size())
}

func TestFileWriter_Write_SpecialCharacters(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "special_chars.txt")

	testData := []byte("Тест с русскими символами\nИ переносами строк\t\nИ табуляцией 🚀")
	writer := &FileWriter{}

	err := writer.Write(testData, testFile)

	assert.NoError(t, err)

	content, err := os.ReadFile(testFile)
	assert.NoError(t, err)
	assert.Equal(t, testData, content)
}

func TestFileWriter_Write_NestedDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	nestedFile := filepath.Join(tmpDir, "nested", "deep", "test_file.txt")

	testData := []byte("Test data in nested directory")
	writer := &FileWriter{}

	err := writer.Write(testData, nestedFile)

	assert.Error(t, err)
}

func TestFileWriter_Write_JSONData(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "output.json")

	jsonData := []byte(`{
		"files": ["access.log"],
		"totalRequestsCount": 100,
		"responseSizeInBytes": {
			"average": 512.75,
			"max": 2048,
			"p95": 1800.5
		}
	}`)

	writer := &FileWriter{}

	err := writer.Write(jsonData, testFile)

	assert.NoError(t, err)

	content, err := os.ReadFile(testFile)
	assert.NoError(t, err)
	assert.Equal(t, jsonData, content)
}

func TestFileWriter_Write_MarkdownData(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "output.md")

	markdownData := []byte(`### Общая информация

|        Метрика        |     Значение |
|:---------------------:|-------------:|
|       Файл(-ы)        | access.log |
|  Количество запросов  |          100 |
| Средний размер ответа |        512b  |`)

	writer := &FileWriter{}

	err := writer.Write(markdownData, testFile)

	assert.NoError(t, err)

	content, err := os.ReadFile(testFile)
	assert.NoError(t, err)
	assert.Equal(t, markdownData, content)
}

func TestFileWriter_Write_FilePermissions(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "permissions_test.txt")

	testData := []byte("Permission test data")
	writer := &FileWriter{}

	err := writer.Write(testData, testFile)
	assert.NoError(t, err)

	info, err := os.Stat(testFile)
	assert.NoError(t, err)

	mode := info.Mode()
	assert.True(t, mode.IsRegular())
}
