package parser

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseLogLineValid(t *testing.T) {
	t.Parallel()

	line := `127.0.0.1 - - [10/Oct/2000:13:55:36 -0700] "GET /apache_pb.gif HTTP/1.0" 200 2326 "http://www.example.com/start.html" "Mozilla/4.08"`

	data, err := ParseLogLine(line)
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1", data.RemoteAddr)
	assert.Equal(t, "GET", data.Method)
	assert.Equal(t, "/apache_pb.gif", data.Resource)
	assert.Equal(t, "HTTP/1.0", data.Protocol)
	assert.Equal(t, 200, data.Status)
	assert.Equal(t, 2326, data.BodyBytesSent)
}

func TestParseLogLineInvalid(t *testing.T) {
	t.Parallel()

	line := "invalid log line"

	_, err := ParseLogLine(line)
	assert.Error(t, err)
}

func TestParseTime(t *testing.T) {
	t.Parallel()

	data := &LogLineData{}
	err := data.parseTime("10/Oct/2000:13:55:36 -0700")
	require.NoError(t, err)

	expected := time.Date(2000, 10, 10, 13, 55, 36, 0, time.FixedZone("", -7*3600))
	assert.Equal(t, expected, data.TimeLocal)
}
