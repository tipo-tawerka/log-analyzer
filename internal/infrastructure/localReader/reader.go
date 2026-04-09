// Package localReader читает локальные файлов логов с поддержкой glob-шаблонов.
package localReader

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/tipo-tawerka/log-analyzer/internal/domain/types"
)

// LocalReader реализует чтение локальных файлов логов с последовательной обработкой множественных файлов.
type LocalReader struct {
	buffer    *bufio.Reader
	curFile   *os.File
	files     []string
	indexFile int
}

// New инициализирует LocalReader для работы с файлами по указанному пути или glob-шаблону.
func (lr *LocalReader) New(file string) error {
	var err error
	lr.files, err = doublestar.FilepathGlob(file)
	if err != nil {
		return err
	}
	if len(lr.files) == 0 {
		return types.ErrInvalidFileFormat
	}
	lr.indexFile = -1
	return lr.open()
}

// ReadLine читает следующую строку из текущего файла, автоматически переключаясь между файлами.
func (lr *LocalReader) ReadLine() (string, error) {
	line, err := lr.buffer.ReadString('\n')
	switch {
	case errors.Is(err, io.EOF):
		if err := lr.open(); err != nil {
			return "", err
		}
		return lr.ReadLine()
	case err != nil:
		return "", err
	default:
		return line, nil
	}
}

// GetFiles возвращает список имен файлов без полного пути.
func (lr *LocalReader) GetFiles() []string {
	result := make([]string, len(lr.files))
	for i, file := range lr.files {
		result[i] = file[strings.LastIndex(file, "/")+1:]
	}
	return result
}

// open последовательно открывает файлы из списка, пропуская недоступные и собирая ошибки.
func (lr *LocalReader) open() error {
	notSuccesFiles := make([]struct{ file, err string }, 0)
	for {
		err := lr.openNextFile()
		switch {
		case err == nil, errors.Is(err, io.EOF):
			if len(notSuccesFiles) == 0 {
				return err
			}
			return fmt.Errorf("%w %+v", types.ErrInvalidFiles, notSuccesFiles)
		default:
			notSuccesFiles = append(notSuccesFiles, struct{ file, err string }{
				file: lr.files[lr.indexFile],
				err:  err.Error()})
		}
	}
}

// openNextFile открывает следующий файл в списке с проверкой существования и типа.
func (lr *LocalReader) openNextFile() error {
	_ = lr.curFile.Close()
	lr.indexFile++
	if lr.indexFile >= len(lr.files) {
		return io.EOF
	}
	var err error
	lr.curFile, err = os.Open(lr.files[lr.indexFile])
	switch {
	case errors.Is(err, os.ErrNotExist):
		return types.ErrNoFoundFile
	case err != nil:
		return err
	case !lr.isAllowedType(lr.files[lr.indexFile]):
		return types.ErrInvalidFileFormat
	default:
		lr.buffer = bufio.NewReaderSize(lr.curFile, 1<<20)
		return nil
	}
}

// isAllowedType проверяет, имеет ли файл разрешенное расширение (.log или .txt).
func (lr *LocalReader) isAllowedType(path string) bool {
	allowedTypes := []string{".log", ".txt"}
	for _, ext := range allowedTypes {
		if strings.HasSuffix(path, ext) {
			return true
		}
	}
	return false
}

// Close закрывает текущий открытый файл и освобождает ресурсы.
func (lr *LocalReader) Close() error {
	err := lr.curFile.Close()
	lr.curFile = nil
	return err
}
