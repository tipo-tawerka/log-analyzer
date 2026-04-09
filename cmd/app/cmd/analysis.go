// Package cmd предоставляет командный интерфейс для анализатора NGINX логов.
// Содержит определения команд cobra и логику их выполнения.
package cmd

import (
	"errors"
	"net/url"
	"runtime"

	"github.com/spf13/cobra"
	"github.com/tipo-tawerka/log-analyzer/internal/application/analysis"
	"github.com/tipo-tawerka/log-analyzer/internal/infrastructure/adocPrinter"
	"github.com/tipo-tawerka/log-analyzer/internal/infrastructure/fileWriter"
	"github.com/tipo-tawerka/log-analyzer/internal/infrastructure/jsonPrinter"
	"github.com/tipo-tawerka/log-analyzer/internal/infrastructure/localReader"
	"github.com/tipo-tawerka/log-analyzer/internal/infrastructure/mdPrinter"
	"github.com/tipo-tawerka/log-analyzer/internal/infrastructure/remoteReader"
)

var analysisCmd = &cobra.Command{
	Use:   "analysis",
	Short: "Анализирует логи NGINX-сервера и формирует статистику",
	Long: `Утилита командной строки для анализа логов NGINX-сервера.

СОБИРАЕМАЯ СТАТИСТИКА:
• Общее количество запросов
• Средний и максимальный размер ответа от сервера
• 95% перцентиль размера ответа от сервера
• Частота встречаемых кодов ответа
• Топ-10 наиболее часто запрашиваемых ресурсов
• Распределение запросов по дням недели в процентном соотношении
• Уникальные используемые протоколы передачи данных

ФОРМАТ ВХОДНЫХ ДАННЫХ:
Обрабатывает логи NGINX в формате:
'$remote_addr - $remote_user [$time_local] "$request" $status $body_bytes_sent "$http_referer" "$http_user_agent"'

Строки, не соответствующие данному формату, логируются с уровнем WARN и пропускаются.`,
	Example: `
  log-analyzer --path logs/*.log --format markdown --output report.md --from 2025-03-01

  log-analyzer --path /var/log/nginx/server.log --format json --output stats.json

  log-analyzer --path https://raw.githubusercontent.com/elastic/examples/master/Common%20Data%20Formats/nginx_logs/nginx_logs --format json --output remote_stats.json --from 2025-01-01 --to 2025-01-31

  log-analyzer --path "logs/2025*" --format adoc --output report.adoc`,
	RunE:          analysisRunE,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute запускает выполнение команды анализа логов.
// Возвращает ошибку, если команда не может быть выполнена.
func Execute() error {
	return analysisCmd.Execute()
}

// ErrProgramm - специальная ошибка для идентификации ошибок программы.
var ErrProgramm = errors.New("")

// analysisRunE выполняет основную логику команды анализа логов.
// Настраивает анализатор в зависимости от входных параметров и запускает анализ.
func analysisRunE(cmd *cobra.Command, _ []string) error {
	path, _ := cmd.Flags().GetString("path")
	format, _ := cmd.Flags().GetString("format")
	output, _ := cmd.Flags().GetString("output")
	from, _ := cmd.Flags().GetString("from")
	to, _ := cmd.Flags().GetString("to")
	analizer := analysis.Analyzer{
		Path:   path,
		Format: format,
		Output: output,
		From:   from,
		To:     to,
		Writer: &fileWriter.FileWriter{},
	}
	switch format {
	case "json":
		analizer.Printer = &jsonPrinter.JsonResult{}
	case "markdown":
		analizer.Printer = &mdPrinter.MDPrinter{}
	case "adoc":
		analizer.Printer = &adocPrinter.ADOCPrinter{}
	}
	if isURL(path) {
		analizer.Input = &remoteReader.RemoteReader{}
	} else {
		analizer.Input = &localReader.LocalReader{}
	}
	err := analizer.Analysis()
	if err != nil {
		return errors.Join(err, ErrProgramm)
	}
	return nil
}

func init() {
	analysisCmd.Flags().StringP("path", "p", "",
		`Путь к одному или нескольким NGINX лог-файлам.
Поддерживаемые типы:
• Локальные файлы: /var/log/nginx/server.log
• Шаблоны (glob): logs/2025*, /path/logs/*.log
• Удалённые файлы: https://example.com/nginx_logs
Форматы файлов: .txt, .log
Программа завершится с ошибкой, если файл не найден или имеет неподдерживаемый формат.
Если был использован шаблон файлов, то все неподдерживаемые файлы будут пропущены и залогированы с уровнем Warn.`)

	analysisCmd.Flags().StringP("format", "f", "json",
		`Формат вывода результатов.
Поддерживаемые форматы:
• json
• markdown
• adoc
Программа завершится с ошибкой при передаче неподдерживаемого формата`)

	analysisCmd.Flags().StringP("output", "o", "",
		`Путь до файла, куда должен быть сохранён результат работы программы.
Расширение файла должно соответствовать формату:
• .json для формата json
• .md для формата markdown  
• .adoc для формата adoc
Программа завершится с ошибкой, если:
- файл по указанному пути уже существует
- директория недоступна для записи
- расширение файла не соответствует ожидаемому`)

	analysisCmd.Flags().String("from", "",
		`Необязательный параметр с датой в формате ISO8601 (YYYY-MM-DD).
Возможные комбинации:
• --from и --to заданы: анализ логов в указанном диапазоне (включительно)
• только --from: анализ с указанной даты по последнюю доступную
• только --to: анализ с первой доступной даты по указанную
• оба не заданы: анализ всех доступных логов
Программа завершится с ошибкой, если from >= to или формат даты некорректен`)

	analysisCmd.Flags().String("to", "",
		`Необязательный параметр с датой в формате ISO8601 (YYYY-MM-DD).
См. описание параметра --from для возможных комбинаций.
Программа завершится с ошибкой, если from >= to или формат даты некорректен`)

	_ = analysisCmd.MarkFlagRequired("path")
	_ = analysisCmd.MarkFlagRequired("output")
}

// isURL проверяет, является ли переданная строка URL-адресом.
// Учитывает особенности Windows путей.
func isURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	if runtime.GOOS == "windows" && len(s) >= 2 && s[1] == ':' {
		return false
	}
	return u.Scheme != ""
}
