package analizator

import (
	"time"

	"github.com/tipo-tawerka/log-analyzer/internal/domain/parser"
	"github.com/tipo-tawerka/log-analyzer/internal/domain/percentil"
)

// LogsData хранит накопленные данные анализа логов и параметры фильтрации по датам.
type LogsData struct {
	files                []string
	countResponses       int
	sumResponses         int
	maxResponses         int
	countCodeResponses   map[int]int
	countRecourses       map[string]int
	countResponsesOnWeek map[string]int
	protocols            map[string]bool
	from                 time.Time
	to                   time.Time
	percentile           *percentil.Percentile
	fromSet              bool
	toSet                bool
}

// NewLogsData создает новый экземпляр LogsData с заданными параметрами фильтрации по датам.
func NewLogsData(from, to time.Time, fromSet, toSet bool) *LogsData {
	return &LogsData{
		countCodeResponses:   make(map[int]int),
		countRecourses:       make(map[string]int),
		countResponsesOnWeek: make(map[string]int),
		protocols:            make(map[string]bool),
		from:                 from,
		to:                   to,
		percentile:           percentil.NewPercentile(),
		fromSet:              fromSet,
		toSet:                toSet,
	}
}

const timeFormat = "2006-01-02"

// SetFiles устанавливает список обрабатываемых файлов.
func (lg *LogsData) SetFiles(files []string) {
	lg.files = make([]string, len(files))
	copy(lg.files, files)
}

// ComputeLogString обрабатывает данные одной строки лога и обновляет накопленную статистику.
func (lg *LogsData) ComputeLogString(data *parser.LogLineData) {
	if !lg.IsInRangeDate(data.TimeLocal) {
		return
	}
	lg.countResponses++
	lg.sumResponses += data.BodyBytesSent
	lg.percentile.Add(float64(data.BodyBytesSent))
	if data.BodyBytesSent > lg.maxResponses {
		lg.maxResponses = data.BodyBytesSent
	}
	lg.countCodeResponses[data.Status]++
	lg.countRecourses[data.Resource]++
	lg.countResponsesOnWeek[lg.formatData(data.TimeLocal)]++
	lg.protocols[data.Protocol] = true
}

// GetResult формирует итоговый результат анализа на основе накопленных данных.
func (lg *LogsData) GetResult() *LogsResult {
	result := &LogsResult{}
	result.ComputeAll(lg)
	return result
}

// formatData форматирует время в строку формата YYYY-MM-DD.
func (lg *LogsData) formatData(t time.Time) string {
	return t.Format(timeFormat)
}

// IsInRangeDate проверяет, попадает ли дата в заданный диапазон времени.
func (lg *LogsData) IsInRangeDate(t time.Time) bool {
	switch {
	case lg.fromSet && lg.toSet:
		return !t.Before(lg.from) && !t.After(lg.to) || lg.from.Equal(t) || lg.to.Equal(t)
	case lg.fromSet:
		return !t.Before(lg.from) || lg.from.Equal(t)
	case lg.toSet:
		return !t.After(lg.to) || lg.to.Equal(t)
	default:
		return true
	}
}
