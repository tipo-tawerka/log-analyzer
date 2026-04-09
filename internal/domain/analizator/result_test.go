package analizator

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/tipo-tawerka/log-analyzer/internal/domain/parser"
)

func TestLogsResult_ComputeAll(t *testing.T) {

	data := NewLogsData(time.Time{}, time.Time{}, false, false)
	data.SetFiles([]string{"test1.log", "test2.log"})

	logData1 := &parser.LogLineData{
		TimeLocal:     time.Date(2025, 1, 15, 12, 0, 0, 0, time.UTC),
		Resource:      "/api/users",
		Status:        200,
		BodyBytesSent: 1024,
		Protocol:      "HTTP/1.1",
	}

	logData2 := &parser.LogLineData{
		TimeLocal:     time.Date(2025, 1, 16, 14, 0, 0, 0, time.UTC),
		Resource:      "/api/posts",
		Status:        404,
		BodyBytesSent: 512,
		Protocol:      "HTTP/2.0",
	}

	logData3 := &parser.LogLineData{
		TimeLocal:     time.Date(2025, 1, 17, 16, 0, 0, 0, time.UTC),
		Resource:      "/api/users",
		Status:        200,
		BodyBytesSent: 2048,
		Protocol:      "HTTP/1.1",
	}

	data.ComputeLogString(logData1)
	data.ComputeLogString(logData2)
	data.ComputeLogString(logData3)

	result := data.GetResult()

	assert.NotNil(t, result)
	assert.Equal(t, 3, result.CountResponses)
	assert.InDelta(t, 1194.67, result.AverageResponses, 0.1)
	assert.Equal(t, 2048.0, result.MaxResponses)
	assert.Greater(t, result.PercentileResponses, 0.0)

	assert.Len(t, result.Files, 2)
	assert.Contains(t, result.Files, "test1.log")
	assert.Contains(t, result.Files, "test2.log")

	assert.Len(t, result.CodeFrequency, 2)
	foundCode200 := false
	foundCode404 := false
	for _, code := range result.CodeFrequency {
		if code.Code == 200 && code.Count == 2 {
			foundCode200 = true
		}
		if code.Code == 404 && code.Count == 1 {
			foundCode404 = true
		}
	}
	assert.True(t, foundCode200)
	assert.True(t, foundCode404)

	assert.Len(t, result.Recourses, 2)
	foundUsers := false
	foundPosts := false
	for _, resource := range result.Recourses {
		if resource.Resource == "/api/users" && resource.Count == 2 {
			foundUsers = true
		}
		if resource.Resource == "/api/posts" && resource.Count == 1 {
			foundPosts = true
		}
	}
	assert.True(t, foundUsers)
	assert.True(t, foundPosts)

	assert.Len(t, result.UnicualProtocols, 2)
	assert.Contains(t, result.UnicualProtocols, "HTTP/1.1")
	assert.Contains(t, result.UnicualProtocols, "HTTP/2.0")

	assert.Len(t, result.Date, 3)
}

func TestLogsResult_roundTwoDecimal(t *testing.T) {
	result := &LogsResult{}

	assert.Equal(t, 1.23, result.roundTwoDecimal(1.234567))
	assert.Equal(t, 1.24, result.roundTwoDecimal(1.235))
	assert.Equal(t, 1.0, result.roundTwoDecimal(1.0))
	assert.Equal(t, 0.0, result.roundTwoDecimal(0.004))
	assert.Equal(t, 0.01, result.roundTwoDecimal(0.005))
}

func TestLogsResult_EmptyData(t *testing.T) {
	data := NewLogsData(time.Time{}, time.Time{}, false, false)
	data.SetFiles([]string{"empty.log"})

	result := data.GetResult()

	assert.NotNil(t, result)
	assert.Equal(t, 0, result.CountResponses)
	assert.Equal(t, 0.0, result.AverageResponses)
	assert.Equal(t, 0.0, result.MaxResponses)
	assert.Equal(t, 0.0, result.PercentileResponses)
	assert.Empty(t, result.CodeFrequency)
	assert.Empty(t, result.Recourses)
	assert.Empty(t, result.Date)
	assert.Empty(t, result.UnicualProtocols)
	assert.Len(t, result.Files, 1)
	assert.Equal(t, "empty.log", result.Files[0])
}

func TestLogsResult_WithDateRange(t *testing.T) {
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 1, 31, 23, 59, 59, 0, time.UTC)
	data := NewLogsData(from, to, true, true)
	data.SetFiles([]string{"dated.log"})

	result := data.GetResult()

	assert.Equal(t, "2025-01-01", result.FromTime)
	assert.Equal(t, "2025-01-31", result.ToTime)
}

func TestLogsResult_WithoutDateRange(t *testing.T) {
	data := NewLogsData(time.Time{}, time.Time{}, false, false)
	data.SetFiles([]string{"undated.log"})

	result := data.GetResult()

	assert.Equal(t, "-", result.FromTime)
	assert.Equal(t, "-", result.ToTime)
}

func TestLogsResult_SortingBehavior(t *testing.T) {
	data := NewLogsData(time.Time{}, time.Time{}, false, false)
	data.SetFiles([]string{"b.log", "a.log", "c.log"})

	resources := []string{"/rare", "/common", "/common", "/common", "/medium", "/medium"}
	codes := []int{500, 200, 200, 200, 404, 404}

	for i, resource := range resources {
		logData := &parser.LogLineData{
			TimeLocal:     time.Date(2025, 1, 15+i, 12, 0, 0, 0, time.UTC),
			Resource:      resource,
			Status:        codes[i],
			BodyBytesSent: 1024,
			Protocol:      "HTTP/1.1",
		}
		data.ComputeLogString(logData)
	}

	result := data.GetResult()

	assert.Equal(t, "a.log", result.Files[0])
	assert.Equal(t, "b.log", result.Files[1])
	assert.Equal(t, "c.log", result.Files[2])

	assert.Equal(t, "/common", result.Recourses[0].Resource)
	assert.Equal(t, 3, result.Recourses[0].Count)
	assert.Equal(t, "/medium", result.Recourses[1].Resource)
	assert.Equal(t, 2, result.Recourses[1].Count)
	assert.Equal(t, "/rare", result.Recourses[2].Resource)
	assert.Equal(t, 1, result.Recourses[2].Count)

	assert.Equal(t, 200, result.CodeFrequency[0].Code)
	assert.Equal(t, 3, result.CodeFrequency[0].Count)
}

func TestLogsResult_DateFormatting(t *testing.T) {
	data := NewLogsData(time.Time{}, time.Time{}, false, false)

	dates := []time.Time{
		time.Date(2025, 1, 13, 12, 0, 0, 0, time.UTC),
		time.Date(2025, 1, 14, 12, 0, 0, 0, time.UTC),
		time.Date(2025, 1, 15, 12, 0, 0, 0, time.UTC),
	}

	for _, date := range dates {
		logData := &parser.LogLineData{
			TimeLocal:     date,
			Resource:      "/test",
			Status:        200,
			BodyBytesSent: 1024,
			Protocol:      "HTTP/1.1",
		}
		data.ComputeLogString(logData)
	}

	result := data.GetResult()

	assert.Equal(t, "2025-01-13", result.Date[0].Date)
	assert.Equal(t, "Monday", result.Date[0].Weekday)
	assert.Equal(t, "2025-01-14", result.Date[1].Date)
	assert.Equal(t, "Tuesday", result.Date[1].Weekday)
	assert.Equal(t, "2025-01-15", result.Date[2].Date)
	assert.Equal(t, "Wednesday", result.Date[2].Weekday)

	for _, dateInfo := range result.Date {
		assert.Equal(t, 1, dateInfo.Count)
		assert.InDelta(t, 33.33, dateInfo.Percent, 0.01)
	}
}
