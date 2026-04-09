package analizator

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/tipo-tawerka/log-analyzer/internal/domain/parser"
)

func TestNewLogsData(t *testing.T) {
	t.Parallel()

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	data := NewLogsData(from, to, true, true)
	assert.NotNil(t, data)
	assert.Equal(t, from, data.from)
	assert.Equal(t, to, data.to)
}

func TestComputeLogString(t *testing.T) {
	t.Parallel()

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	data := NewLogsData(from, to, true, true)

	logData := &parser.LogLineData{
		Status:        200,
		BodyBytesSent: 1024,
		Resource:      "/test",
		Protocol:      "HTTP/1.1",
		TimeLocal:     time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC),
	}

	data.ComputeLogString(logData)

	assert.Equal(t, 1, data.countResponses)
	assert.Equal(t, 1024, data.sumResponses)
	assert.Equal(t, 1, data.countCodeResponses[200])
	assert.Equal(t, 1, data.countRecourses["/test"])
}

func TestGetResult(t *testing.T) {
	t.Parallel()

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	data := NewLogsData(from, to, false, false)

	logData := &parser.LogLineData{
		Status:        404,
		BodyBytesSent: 512,
		Resource:      "/api",
		Protocol:      "HTTP/2.0",
		TimeLocal:     time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC),
	}

	data.ComputeLogString(logData)
	result := data.GetResult()

	assert.Equal(t, 1, result.CountResponses)
	assert.Equal(t, 512.0, result.AverageResponses)
	assert.Len(t, result.CodeFrequency, 1)
	assert.Equal(t, 404, result.CodeFrequency[0].Code)
}
