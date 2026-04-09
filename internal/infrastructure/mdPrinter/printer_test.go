package mdPrinter

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tipo-tawerka/log-analyzer/internal/domain/analizator"
)

func TestMDPrinterBasic(t *testing.T) {
	t.Parallel()

	printer := &MDPrinter{}
	data := &analizator.LogsResult{
		CountResponses:   100,
		AverageResponses: 1024.5,
		Files:            []string{"test.log"},
		FromTime:         "2024-01-01",
		ToTime:           "2024-01-31",
		Recourses: []analizator.RecoursesInfo{
			{Resource: "/test", Count: 50},
		},
		CodeFrequency: []analizator.CodeResponsesInfo{
			{Code: 200, Count: 80},
		},
	}

	result, err := printer.PrintResult(data)
	require.NoError(t, err)
	assert.Contains(t, string(result), "Общая информация")
	assert.Contains(t, string(result), "100")
	assert.Contains(t, string(result), "/test")
}

func TestAlignCell(t *testing.T) {
	t.Parallel()

	printer := &MDPrinter{}

	assert.Equal(t, "test    ", printer.alignCell("test", 8, AlignLeft))
	assert.Equal(t, "    test", printer.alignCell("test", 8, AlignRight))
	assert.Equal(t, "  test  ", printer.alignCell("test", 8, AlignCenter))
}
