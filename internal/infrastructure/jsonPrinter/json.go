// Package jsonPrinter форматирует результаты анализа в JSON формат.
package jsonPrinter

import (
	"encoding/json"

	"github.com/tipo-tawerka/log-analyzer/internal/domain/analizator"
)

// JsonResult представляет структуру для JSON вывода результатов анализа логов.
type JsonResult struct {
	Files         []string `json:"files"`
	CountRequests int      `json:"totalRequestsCount"`
	ResponseSize  struct {
		Average float64 `json:"average"`
		Max     float64 `json:"max"`
		P95     float64 `json:"p95"`
	} `json:"responseSizeInBytes"`
	Resources []struct {
		Resource string `json:"resource"`
		Count    int    `json:"totalRequestsCount"`
	} `json:"resources"`
	StatusCodes []struct {
		Code  int `json:"code"`
		Count int `json:"totalResponsesCount"`
	} `json:"responseCodes"`
	RequestsPerDate []struct {
		Date    string  `json:"date"`
		Weekday string  `json:"weekday"`
		Count   int     `json:"totalRequestsCount"`
		Percent float64 `json:"totalRequestsPercentage"`
	} `json:"requestsPerDate"`
	UniqueProtocols []string `json:"uniqueProtocols"`
}

// MaxResourcesToShow определяет максимальное количество ресурсов для вывода в отчете.
const MaxResourcesToShow = 10

// PrintResult преобразует результаты анализа логов в JSON формат.
func (jr *JsonResult) PrintResult(data *analizator.LogsResult) ([]byte, error) {
	jr.Files = data.Files
	jr.CountRequests = data.CountResponses
	jr.ResponseSize.Average = data.AverageResponses
	jr.ResponseSize.Max = data.MaxResponses
	jr.ResponseSize.P95 = data.PercentileResponses

	for i := 0; i < len(data.Recourses) && i < MaxResourcesToShow; i++ {
		jr.Resources = append(jr.Resources, struct {
			Resource string `json:"resource"`
			Count    int    `json:"totalRequestsCount"`
		}{
			Resource: data.Recourses[i].Resource,
			Count:    data.Recourses[i].Count,
		})
	}

	for _, codeInfo := range data.CodeFrequency {
		jr.StatusCodes = append(jr.StatusCodes, struct {
			Code  int `json:"code"`
			Count int `json:"totalResponsesCount"`
		}{
			Code:  codeInfo.Code,
			Count: codeInfo.Count,
		})
	}

	for _, dateInfo := range data.Date {
		jr.RequestsPerDate = append(jr.RequestsPerDate, struct {
			Date    string  `json:"date"`
			Weekday string  `json:"weekday"`
			Count   int     `json:"totalRequestsCount"`
			Percent float64 `json:"totalRequestsPercentage"`
		}{
			Date:    dateInfo.Date,
			Weekday: dateInfo.Weekday,
			Count:   dateInfo.Count,
			Percent: dateInfo.Percent,
		})
	}
	jr.UniqueProtocols = data.UnicualProtocols
	return json.Marshal(jr)
}
