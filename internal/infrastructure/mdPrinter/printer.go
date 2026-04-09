// Package mdPrinter форматирует результаты анализа логов в Markdown формат.
package mdPrinter

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/tipo-tawerka/log-analyzer/internal/domain/analizator"
)

// MDPrinter реализует форматирование результатов анализа в Markdown.
type MDPrinter struct {
	data   *analizator.LogsResult
	output strings.Builder
}

// MDTableSet представляет структуру для создания Markdown таблиц.
type MDTableSet struct {
	Header []string
	Rows   [][]string
	Aligns []string
}

// Константы для выравнивания содержимого ячеек в таблицах.
const (
	AlignLeft   = "<" // Выравнивание по левому краю
	AlignCenter = "^" // Выравнивание по центру
	AlignRight  = ">" // Выравнивание по правому краю
)

// PrintResult преобразует результаты анализа логов в Markdown формат.
func (p *MDPrinter) PrintResult(data *analizator.LogsResult) ([]byte, error) {
	p.data = data
	p.h3("Общая информация\n")
	p.table(p.generateMetricsTable())
	p.plainText("\n")
	p.h3("Запрашиваемые ресурсы\n")
	p.table(p.generateRecoursesTable())
	p.plainText("\n")
	p.h3("Коды ответа\n")
	p.table(p.generateStatusCodesTable())
	p.plainText("\n")
	p.h3("Запросы по датам\n")
	p.table(p.generateRequestsPerDateTable())
	p.plainText("\n")
	p.h3("Уникальные протоколы\n")
	p.table(p.generateUniqueProtocolsTable())
	return []byte(p.output.String()), nil
}

// h3 добавляет заголовок третьего уровня в Markdown формате.
func (p *MDPrinter) h3(title string) {
	p.output.WriteString("### " + title + "\n")
}

// plainText добавляет обычный текст в вывод без форматирования.
func (p *MDPrinter) plainText(text string) {
	p.output.WriteString(text)
}

// table генерирует и добавляет таблицу в Markdown формате с автоматическим выравниванием колонок.
func (p *MDPrinter) table(table MDTableSet) {
	lensColumns := make([]int, len(table.Header))
	p.printHeader(table, lensColumns)
	for _, row := range table.Rows {
		for i, cell := range row {
			p.printCell(cell, lensColumns, table.Aligns, i)
		}
		p.output.WriteString("|\n")
	}
}

// printHeader выводит заголовок таблицы и вычисляет оптимальную ширину колонок.
func (p *MDPrinter) printHeader(table MDTableSet, lensColumns []int) {
	for i, header := range table.Header {
		mx := len([]rune(header))
		for _, row := range table.Rows {
			if len([]rune(row[i])) > mx {
				mx = len(row[i])
			}
		}
		lensColumns[i] = mx
		p.printCell(header, lensColumns, table.Aligns, i)
	}
	if len(table.Header) == 0 {
		return
	}
	p.output.WriteString("|\n")
	for i := range table.Header {
		if i >= len(table.Aligns) {
			p.output.WriteString("|" + strings.Repeat("-", lensColumns[i]+2))
			continue
		}
		switch table.Aligns[i] {
		case AlignLeft:
			p.output.WriteString("|:" + strings.Repeat("-", lensColumns[i]+1))
		case AlignCenter:
			p.output.WriteString(fmt.Sprintf("|:%s:", strings.Repeat("-", lensColumns[i])))
		case AlignRight:
			p.output.WriteString(fmt.Sprintf("|%s:", strings.Repeat("-", lensColumns[i]+1)))
		default:
			p.output.WriteString("|" + strings.Repeat("-", lensColumns[i]+2))
		}
	}
	p.output.WriteString("|\n")
}

// printCell выводит одну ячейку таблицы с правильным выравниванием и отступами.
func (p *MDPrinter) printCell(cell string, lensColumns []int, aligns []string, index int) {
	var align string
	if index < len(aligns) {
		align = aligns[index]
	} else {
		align = AlignLeft
	}
	alignedCell := p.alignCell(cell, lensColumns[index], align)
	p.output.WriteString(fmt.Sprintf("| %s ", alignedCell))
}

// alignCell выравнивает содержимое ячейки по заданной ширине и направлению выравнивания.
func (p *MDPrinter) alignCell(content string, length int, align string) string {
	switch align {
	case AlignRight:
		return fmt.Sprintf("%*s", length, content)
	case AlignCenter:
		padding := length - len([]rune(content))
		leftPadding := padding / 2
		rightPadding := padding - leftPadding
		return fmt.Sprintf("%s%s%s", strings.Repeat(" ", leftPadding),
			content, strings.Repeat(" ", rightPadding))
	case AlignLeft:
		fallthrough
	default:
		return fmt.Sprintf("%-*s", length, content)
	}
}

// generateMetricsTable создает таблицу с общими метриками анализа логов в Markdown формате.
func (p *MDPrinter) generateMetricsTable() MDTableSet {
	filesBuilder := strings.Builder{}
	for i, file := range p.data.Files {
		filesBuilder.WriteString(fmt.Sprintf("`%s`", file))
		if i != len(p.data.Files)-1 {
			filesBuilder.WriteString(", ")
		}
	}
	return MDTableSet{
		Header: []string{"Метрика", "Значение"},
		Rows: [][]string{
			{"Файл(-ы)", filesBuilder.String()},
			{"Начальная дата", p.data.FromTime},
			{"Конечная дата", p.data.ToTime},
			{"Количество запросов", fmt.Sprintf("%d", p.data.CountResponses)},
			{"Средний размер ответа", fmt.Sprintf("%.2fb", p.data.AverageResponses)},
			{"Максимальный размер ответа", fmt.Sprintf("%.2fb", p.data.MaxResponses)},
			{"95p размера ответа", fmt.Sprintf("%.2fb", p.data.PercentileResponses)},
		},
		Aligns: []string{AlignCenter, AlignLeft},
	}
}

// MaxResourcesToShow определяет максимальное количество ресурсов для отображения в таблице.
const MaxResourcesToShow = 10

// generateRecoursesTable создает таблицу наиболее часто запрашиваемых ресурсов.
func (p *MDPrinter) generateRecoursesTable() MDTableSet {
	resources := make([][]string, 0, MaxResourcesToShow)
	for i := 0; i < len(p.data.Recourses) && i < MaxResourcesToShow; i++ {
		resources = append(resources, []string{
			fmt.Sprintf("`%s`", p.data.Recourses[i].Resource),
			fmt.Sprintf("%d", p.data.Recourses[i].Count),
		})
	}
	return MDTableSet{
		Header: []string{"Ресурс", "Количество"},
		Rows:   resources,
		Aligns: []string{AlignCenter, AlignRight},
	}
}

// generateStatusCodesTable создает таблицу статистики по HTTP кодам ответов.
func (p *MDPrinter) generateStatusCodesTable() MDTableSet {
	codes := make([][]string, 0, 16)
	for _, codeInfo := range p.data.CodeFrequency {
		codes = append(codes, []string{
			fmt.Sprintf("%d", codeInfo.Code),
			http.StatusText(codeInfo.Code),
			fmt.Sprintf("%d", codeInfo.Count),
		})
	}
	return MDTableSet{
		Header: []string{"Код", "Имя", "Количество"},
		Rows:   codes,
		Aligns: []string{AlignCenter, AlignCenter, AlignRight},
	}
}

// generateRequestsPerDateTable создает таблицу распределения запросов по датам с указанием дня недели и процентного соотношения.
func (p *MDPrinter) generateRequestsPerDateTable() MDTableSet {
	dates := make([][]string, 0, len(p.data.Date))
	for _, dateInfo := range p.data.Date {
		dates = append(dates, []string{
			dateInfo.Date,
			dateInfo.Weekday,
			fmt.Sprintf("%d", dateInfo.Count),
			fmt.Sprintf("%.2f%%", dateInfo.Percent),
		})
	}
	return MDTableSet{
		Header: []string{"Дата", "День недели", "Количество",
			"Процент от общего числа запросов"},
		Rows:   dates,
		Aligns: []string{AlignCenter, AlignCenter, AlignCenter, AlignCenter},
	}
}

// generateUniqueProtocolsTable создает таблицу уникальных протоколов, использованных в запросах.
func (p *MDPrinter) generateUniqueProtocolsTable() MDTableSet {
	protocols := make([][]string, 0, len(p.data.UnicualProtocols))
	for _, protocol := range p.data.UnicualProtocols {
		protocols = append(protocols, []string{protocol})
	}
	return MDTableSet{
		Header: []string{"Протокол"},
		Rows:   protocols,
		Aligns: []string{AlignCenter},
	}
}
