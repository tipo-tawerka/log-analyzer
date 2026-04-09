// Package fileWriter записывает данные  в файлы с проверкой их существования.
package fileWriter

import (
	"errors"
	"os"
	"syscall"

	"github.com/tipo-tawerka/log-analyzer/internal/domain/types"
)

// FileWriter реализует запись данных в файлы с контролем их существования.
type FileWriter struct{}

// Write записывает данные в файл, предварительно проверяя его отсутствие.
func (fw *FileWriter) Write(data []byte, file string) error {
	_, err := os.Stat(file)
	switch {
	case errors.Is(err, os.ErrNotExist):
		out, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
		switch {
		case errors.Is(err, syscall.EACCES):
			return types.ErrPermissionDirDenied
		case err != nil:
			return err
		default:
			defer func() {
				_ = out.Close()
			}()
			_, err = out.Write(data)
			return err
		}
	case err != nil:
		return err
	default:
		return types.ErrFileAlreadyExists
	}
}
