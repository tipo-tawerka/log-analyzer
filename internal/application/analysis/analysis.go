// Package analysis занимается анализом логов и выводом результата.
package analysis

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/tipo-tawerka/log-analyzer/internal/domain/IO"
	"github.com/tipo-tawerka/log-analyzer/internal/domain/analizator"
	"github.com/tipo-tawerka/log-analyzer/internal/domain/parser"
	"github.com/tipo-tawerka/log-analyzer/internal/domain/types"
)

// Analyzer для хранения интерфейсов и входных данных.
type Analyzer struct {
	Input                          IO.ReaderLogs
	Printer                        IO.PrinterLogs
	Writer                         IO.WriterLogs
	From, To, Format, Output, Path string
}

const timeFormat = "2006-01-02"

// Analysis выполняет полный цикл анализа логов: чтение, парсинг, анализ и вывод результатов.
// Обрабатывает входные параметры, валидирует, читает файлы построчно и формирует итоговую статистику.
func (al *Analyzer) Analysis() error {
	var err error
	existFrom := al.From != ""
	existTo := al.To != ""
	var timeFrom, timeTo time.Time
	if existFrom {
		timeFrom, err = al.parseData(al.From)
		if err != nil {
			return err
		}
	}
	if existTo {
		timeTo, err = al.parseData(al.To)
		if err != nil {
			return err
		}
	}
	if existFrom && existTo && timeFrom.After(timeTo) {
		slog.Error("Некорректный диапазон дат: дата 'from' позже даты 'to'",
			"module", "analysis",
			"function", "Analysis",
			"from", al.From,
			"to", al.To)
		return types.ErrInvalidDateFormat
	}
	err = al.isValidFileFormat()
	if err != nil {
		slog.Error("неверный формат выходного файла",
			"module", "analysis",
			"function", "Analysis",
			"error", err)
		return types.ErrInvalidFileFormat
	}
	analizer := analizator.NewLogsData(timeFrom, timeTo, existFrom, existTo)
	err = al.Input.New(al.Path)
	if err != nil {
		slog.Error("Ошибка инициализации читателя логов",
			"module", "analysis", "function", "Analysis", "error", err)
		return err
	}
	analizer.SetFiles(al.Input.GetFiles())
	slog.Info("Начало анализа логов",
		"module", "analysis", "function", "Analysis")
	for {
		line, err := al.Input.ReadLine()
		switch {
		case errors.Is(err, io.EOF):
			slog.Info("Анализ логов завершен, приступаем к форматированию",
				"module", "analysis", "function", "Analysis")
			result := analizer.GetResult()
			dataResult, err := al.Printer.PrintResult(result)
			if err != nil {
				slog.Error("Ошибка форматирования результата",
					"module", "analysis", "function", "Analysis", "error", err)
				return err
			}
			err = al.Writer.Write(dataResult, al.Output)
			if err != nil {
				slog.Error("Ошибка записи результата",
					"module", "analysis", "function", "Analysis", "error", err)
			}
			return err
		case errors.Is(err, types.ErrInvalidFiles):
			slog.Warn("Пропуск файлов некорректных файлов",
				"module", "analysis", "function", "Analysis", "error", err)
			continue
		case err != nil:
			slog.Error("Ошибка чтения строки лога",
				"module", "analysis", "function", "Analysis", "error", err)
			return err
		default:
			logData, err := parser.ParseLogLine(line)
			if err != nil {
				slog.Warn("строка не соответствует формату лога",
					"module", "analysis", "function", "Analysis",
					"line", line, "error", err)
				continue
			}
			analizer.ComputeLogString(logData)
		}
	}
}

// parseData преобразует строку даты в формате YYYY-MM-DD в time.Time.
func (al *Analyzer) parseData(date string) (time.Time, error) {
	times, err := time.Parse(timeFormat, date)
	if err != nil {
		slog.Error("Неверный формат даты",
			"module", "analysis",
			"function", "parseData",
			"date", date, "error", err)
		return times, types.ErrInvalidDateFormat
	}
	return times, nil
}

const blankOutFileError = "ожидалось расширение файла %s для формата %s, а получено: %s"

// isValidFileFormat проверяет, соответствует ли расширение выходного файла указанному формату.
func (al *Analyzer) isValidFileFormat() error {
	outFormat := al.Output[strings.LastIndex(al.Output, ".")+1:]
	switch al.Format {
	case "markdown":
		if outFormat != "md" {
			return fmt.Errorf(blankOutFileError, "md", al.Format, outFormat)
		}
	case "json", "adoc":
		if outFormat != al.Format {
			return fmt.Errorf(blankOutFileError, al.Format, al.Format, outFormat)
		}
	default:
		return fmt.Errorf("неизвестный формат вывода: %s", al.Format)
	}
	return nil
}
