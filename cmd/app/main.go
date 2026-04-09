// Package main содержит точку входа для анализатора NGINX логов.
// Приложение обрабатывает логи веб-сервера NGINX.
package main

import (
	"errors"
	"log/slog"
	"os"

	"github.com/tipo-tawerka/log-analyzer/cmd/app/cmd"
	"github.com/tipo-tawerka/log-analyzer/internal/domain/types"
)

func init() {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)
}

// main - точка входа в приложение анализатора NGINX логов.
// Инициализирует логгер и запускает выполнение команды анализа.
// Обрабатывает различные типы ошибок и устанавливает соответствующие коды выхода.
func main() {
	slog.Info("Программа запустилась",
		"package", "main", "function", "main")
	err := cmd.Execute()
	switch {
	case (err != nil) && !errors.Is(err, cmd.ErrProgramm):
		fallthrough
	case errors.Is(err, types.ErrIncorrectUsage):
		slog.Error("Некорректное использование программы",
			"package", "main",
			"function", "main", "error", err)
		os.Exit(2)
	case err != nil:
		slog.Error("непредвиденная ошибка во время выполнения программы",
			"package", "main",
			"function", "main", "error", err)
		os.Exit(1)
	default:
		slog.Info("Программа завершила работу успешно",
			"package", "main", "function", "main")
		os.Exit(0)
	}
}
