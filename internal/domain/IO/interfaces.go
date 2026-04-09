// Package IO содержит интерфейсы для ввода-вывода.
package IO

import (
	"github.com/tipo-tawerka/log-analyzer/internal/domain/analizator"
)

// PrinterLogs интерфейс для форматирования результатов анализа логов.
type PrinterLogs interface {
	PrintResult(data *analizator.LogsResult) ([]byte, error)
}

// ReaderLogs интерфейс для чтения лог-файлов.
type ReaderLogs interface {
	New(string) error
	ReadLine() (string, error)
	GetFiles() []string
	Close() error
}

// WriterLogs интерфейс для записи результатов анализа в файл.
type WriterLogs interface {
	Write([]byte, string) error
}
