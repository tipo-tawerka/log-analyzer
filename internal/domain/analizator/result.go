// Package analizator содержит структуры и методы для формирования результатов анализа логов.
package analizator

import (
	"math"
	"slices"
	"sort"
	"time"
)

// DateInfo содержит информацию о количестве запросов по конкретной дате.
type DateInfo struct {
	Date    string
	Weekday string
	Count   int
	Percent float64
}

// CodeResponsesInfo содержит статистику по кодам HTTP ответов.
type CodeResponsesInfo struct {
	Code  int
	Count int
}

// RecoursesInfo содержит статистику по запрашиваемым ресурсам.
type RecoursesInfo struct {
	Resource string
	Count    int
}

// LogsResult представляет итоговый результат анализа логов со всей собранной статистикой.
type LogsResult struct {
	Files               []string
	CountResponses      int
	AverageResponses    float64
	MaxResponses        float64
	PercentileResponses float64
	CodeFrequency       []CodeResponsesInfo
	Recourses           []RecoursesInfo
	Date                []DateInfo
	UnicualProtocols    []string
	FromTime            string
	ToTime              string
}

// computeSizeResponses вычисляет метрики размеров ответов: количество, среднее, максимум и 95-й перцентиль.
func (ls *LogsResult) computeSizeResponses(data *LogsData) {
	ls.CountResponses = data.countResponses
	if data.countResponses > 0 {
		ls.AverageResponses = ls.roundTwoDecimal(float64(data.sumResponses) / float64(data.countResponses))
	} else {
		ls.AverageResponses = 0
	}
	ls.MaxResponses = float64(data.maxResponses)
	if data.countResponses > 0 {
		ls.PercentileResponses = ls.roundTwoDecimal(data.percentile.GetPercentile(95.0))
	} else {
		ls.PercentileResponses = 0
	}
}

// computeTimeRange определяет временной диапазон анализа на основе установленных границ фильтрации.
func (ls *LogsResult) computeTimeRange(data *LogsData) {
	if data.toSet {
		ls.ToTime = data.formatData(data.to)
	} else {
		ls.ToTime = "-"
	}
	if data.fromSet {
		ls.FromTime = data.formatData(data.from)
	} else {
		ls.FromTime = "-"
	}
}

// computeCodeResponses формирует и сортирует статистику по HTTP кодам ответов по убыванию частоты.
func (ls *LogsResult) computeCodeResponses(data *LogsData) {
	for code, count := range data.countCodeResponses {
		ls.CodeFrequency = append(ls.CodeFrequency, CodeResponsesInfo{
			Code:  code,
			Count: count,
		})
	}
	sort.Slice(ls.CodeFrequency, func(i, j int) bool {
		if ls.CodeFrequency[i].Count != ls.CodeFrequency[j].Count {
			return ls.CodeFrequency[i].Count > ls.CodeFrequency[j].Count
		}
		return ls.CodeFrequency[i].Code > ls.CodeFrequency[j].Code
	})
}

// computeRecurses формирует и сортирует статистику по запрашиваемым ресурсам по убыванию частоты обращений.
func (ls *LogsResult) computeRecurses(data *LogsData) {
	for resource, count := range data.countRecourses {
		ls.Recourses = append(ls.Recourses, RecoursesInfo{
			Resource: resource,
			Count:    count,
		})
	}
	sort.Slice(ls.Recourses, func(i, j int) bool {
		if ls.Recourses[i].Count != ls.Recourses[j].Count {
			return ls.Recourses[i].Count > ls.Recourses[j].Count
		}
		return ls.Recourses[i].Resource > ls.Recourses[j].Resource
	})
}

// computeDateInfo вычисляет статистику по датам с указанием дня недели и процентного соотношения запросов.
func (ls *LogsResult) computeDateInfo(data *LogsData) {
	for dateStr, count := range data.countResponsesOnWeek {
		date, _ := time.Parse(timeFormat, dateStr)
		weekDay := date.Weekday().String()
		percent := ls.roundTwoDecimal((float64(count) / float64(data.countResponses)) * 100)
		ls.Date = append(ls.Date, DateInfo{
			Date:    dateStr,
			Weekday: weekDay,
			Count:   count,
			Percent: percent,
		})
	}
	sort.Slice(ls.Date, func(i, j int) bool {
		return ls.Date[i].Date < ls.Date[j].Date
	})
}

// computeProtocols собирает и сортирует список уникальных протоколов, использованных в запросах.
func (ls *LogsResult) computeProtocols(data *LogsData) {
	for protocol := range data.protocols {
		ls.UnicualProtocols = append(ls.UnicualProtocols, protocol)
	}
	slices.Sort(ls.UnicualProtocols)
}

// computeFiles копирует и сортирует список обработанных файлов.
func (ls *LogsResult) computeFiles(data *LogsData) {
	ls.Files = append(ls.Files, data.files...)
	slices.Sort(ls.Files)
}

// ComputeAll вычисляет все разделы статистики на основе накопленных данных анализа.
func (ls *LogsResult) ComputeAll(data *LogsData) {
	ls.computeFiles(data)
	ls.computeSizeResponses(data)
	ls.computeTimeRange(data)
	ls.computeCodeResponses(data)
	ls.computeRecurses(data)
	ls.computeDateInfo(data)
	ls.computeProtocols(data)
}

// roundTwoDecimal округляет число до двух знаков после запятой.
func (ls *LogsResult) roundTwoDecimal(f float64) float64 {
	return math.Round(f*100) / 100
}
