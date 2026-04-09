package analysis

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tipo-tawerka/log-analyzer/internal/domain/analizator"
)

type mockReader struct {
	lines    []string
	index    int
	newError error
}

func (m *mockReader) New(path string) error {
	return m.newError
}

func (m *mockReader) ReadLine() (string, error) {
	if m.index >= len(m.lines) {
		return "", io.EOF
	}
	line := m.lines[m.index]
	m.index++
	return line, nil
}

func (m *mockReader) GetFiles() []string {
	return []string{"test.log"}
}

func (m *mockReader) Close() error {
	return nil
}

type mockWriter struct {
	written []byte
	err     error
}

func (m *mockWriter) Write(data []byte, filename string) error {
	m.written = data
	return m.err
}

type mockPrinter struct {
	err error
}

func (m *mockPrinter) PrintResult(data *analizator.LogsResult) ([]byte, error) {
	return []byte("test output"), m.err
}

func TestAnalyzerParseData(t *testing.T) {
	t.Parallel()

	analyzer := &Analyzer{}

	parsedTime, err := analyzer.parseData("2024-01-15")
	require.NoError(t, err)

	expected := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, expected, parsedTime)
}

func TestAnalyzerParseDataInvalid(t *testing.T) {
	t.Parallel()

	analyzer := &Analyzer{}

	_, err := analyzer.parseData("invalid-date")
	assert.Error(t, err)
}

func TestAnalyzerInvalidFormat(t *testing.T) {
	t.Parallel()

	analyzer := &Analyzer{
		Format: "invalid",
		Output: "test.txt",
	}

	err := analyzer.isValidFileFormat()
	assert.Error(t, err)
}

func TestAnalyzerValidFormats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		format string
		output string
	}{
		{"json", "test.json"},
		{"markdown", "test.md"},
		{"adoc", "test.adoc"},
	}

	for _, tt := range tests {
		analyzer := &Analyzer{
			Format: tt.format,
			Output: tt.output,
		}
		err := analyzer.isValidFileFormat()
		assert.NoError(t, err)
	}
}

func TestAnalysisSuccess(t *testing.T) {
	t.Parallel()

	reader := &mockReader{
		lines: []string{`127.0.0.1 - - [10/Oct/2000:13:55:36 -0700] "GET /test HTTP/1.0" 200 1024 "ref" "agent"`},
	}
	writer := &mockWriter{}
	printer := &mockPrinter{}

	analyzer := &Analyzer{
		Input:   reader,
		Writer:  writer,
		Printer: printer,
		Format:  "json",
		Output:  "test.json",
		From:    "2000-01-01",
		To:      "2000-12-31",
		Path:    "test.log",
	}

	err := analyzer.Analysis()
	require.NoError(t, err)
	assert.Equal(t, []byte("test output"), writer.written)
}

func TestAnalysisWriterError(t *testing.T) {
	t.Parallel()

	reader := &mockReader{
		lines: []string{`127.0.0.1 - - [10/Oct/2000:13:55:36 -0700] "GET /test HTTP/1.0" 200 1024 "ref" "agent"`},
	}
	writer := &mockWriter{
		err: errors.New("write error"),
	}
	printer := &mockPrinter{}

	analyzer := &Analyzer{
		Input:   reader,
		Writer:  writer,
		Printer: printer,
		Format:  "json",
		Output:  "test.json",
		Path:    "test.log",
	}

	err := analyzer.Analysis()
	assert.Error(t, err)
}

func TestAnalysisPrinterError(t *testing.T) {
	t.Parallel()

	reader := &mockReader{
		lines: []string{`127.0.0.1 - - [10/Oct/2000:13:55:36 -0700] "GET /test HTTP/1.0" 200 1024 "ref" "agent"`},
	}
	writer := &mockWriter{}
	printer := &mockPrinter{
		err: errors.New("printer error"),
	}

	analyzer := &Analyzer{
		Input:   reader,
		Writer:  writer,
		Printer: printer,
		Format:  "json",
		Output:  "test.json",
		Path:    "test.log",
	}

	err := analyzer.Analysis()
	assert.Error(t, err)
}

func TestAnalysisInvalidDateRange(t *testing.T) {
	t.Parallel()

	analyzer := &Analyzer{
		From: "2024-12-31",
		To:   "2024-01-01",
	}

	err := analyzer.Analysis()
	assert.Error(t, err)
}

func TestAnalysisInvalidFileExtension(t *testing.T) {
	t.Parallel()

	analyzer := &Analyzer{
		Format: "json",
		Output: "test.txt",
	}

	err := analyzer.Analysis()
	assert.Error(t, err)
}
