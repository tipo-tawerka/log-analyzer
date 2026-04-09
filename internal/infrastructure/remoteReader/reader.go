// Package remoteReader читает удаленные файлов логов по HTTP/HTTPS.
package remoteReader

import (
	"bufio"
	"io"
	"net/http"
	"strings"

	"github.com/tipo-tawerka/log-analyzer/internal/domain/types"
)

// RemoteReader реализует чтение удаленных файлов логов через HTTP запросы.
type RemoteReader struct {
	buffer     *bufio.Reader
	resp       *http.Response
	strRequest string
}

// New инициализирует RemoteReader для загрузки удаленного файла по указанному URL.
func (rt *RemoteReader) New(path string) error {
	rt.strRequest = path
	if !rt.isAllowedType(path) {
		return types.ErrInvalidFileFormat
	}
	resp, err := http.Get(path)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return types.ErrNoFoundFile
	}
	rt.buffer = bufio.NewReaderSize(resp.Body, 1<<20)
	rt.resp = resp
	return nil
}

// ReadLine читает следующую строку из удаленного файла.
func (rt *RemoteReader) ReadLine() (string, error) {
	line, err := rt.buffer.ReadString('\n')
	if err != nil {
		_ = rt.Close()
		return line, err
	}
	return line, nil
}

// GetFiles возвращает имя удаленного файла извлеченное из URL.
func (rt *RemoteReader) GetFiles() []string {
	return []string{rt.strRequest[strings.LastIndex(rt.strRequest, "/")+1:]}
}

// Close закрывает HTTP соединение и освобождает ресурсы.
func (rt *RemoteReader) Close() error {
	_, _ = io.Copy(io.Discard, rt.buffer)
	return rt.resp.Body.Close()
}

// isAllowedType проверяет, имеет ли URL разрешенное расширение файла (.log или .txt).
func (rt *RemoteReader) isAllowedType(path string) bool {
	allowedTypes := []string{".log", ".txt"}
	for _, ext := range allowedTypes {
		if strings.HasSuffix(path, ext) {
			return true
		}
	}
	return false
}
