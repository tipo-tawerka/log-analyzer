package adocPrinter

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tipo-tawerka/log-analyzer/internal/domain/analizator"
)

func TestADOCPrinterBasic(t *testing.T) {
	t.Parallel()

	printer := &ADOCPrinter{}
	data := &analizator.LogsResult{
		CountResponses:   50,
		AverageResponses: 2048.7,
		Files:            []string{"access.log"},
		FromTime:         "2024-02-01",
		ToTime:           "2024-02-28",
		Recourses: []analizator.RecoursesInfo{
			{Resource: "/api", Count: 25},
		},
		CodeFrequency: []analizator.CodeResponsesInfo{
			{Code: 404, Count: 10},
		},
	}

	result, err := printer.PrintResult(data)
	require.NoError(t, err)
	assert.Contains(t, string(result), "=== Общая информация")
	assert.Contains(t, string(result), "50")
	assert.Contains(t, string(result), "/api")
	assert.Contains(t, string(result), "|===")
}

func TestAlignCellADOC(t *testing.T) {
	t.Parallel()

	printer := &ADOCPrinter{}

	assert.Equal(t, "data    ", printer.alignCell("data", 8, AlignLeft))
	assert.Equal(t, "    data", printer.alignCell("data", 8, AlignRight))
	assert.Equal(t, "  data  ", printer.alignCell("data", 8, AlignCenter))
}
