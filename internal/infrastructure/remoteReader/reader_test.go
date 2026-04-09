package remoteReader

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tipo-tawerka/log-analyzer/internal/domain/types"
)

func TestRemoteReader_New_ValidURL(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("test content"))
	}))
	defer server.Close()

	rr := &RemoteReader{}
	err := rr.New(server.URL + "/test.log")
	assert.NoError(t, err)
	_ = rr.Close()
}

func TestRemoteReader_New_InvalidFileFormat(t *testing.T) {
	t.Parallel()
	rr := &RemoteReader{}
	err := rr.New("http://example.com/test.xml")
	assert.ErrorIs(t, err, types.ErrInvalidFileFormat)
}

func TestRemoteReader_ReadLine(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("line1\nline2\n"))
	}))
	defer server.Close()

	rr := &RemoteReader{}
	err := rr.New(server.URL + "/test.log")
	assert.NoError(t, err)

	line, err := rr.ReadLine()
	assert.NoError(t, err)
	assert.Equal(t, "line1\n", line)
}

func TestRemoteReader_GetFiles(t *testing.T) {
	t.Parallel()
	rr := &RemoteReader{}
	rr.strRequest = "https://example.com/path/logfile.log"
	files := rr.GetFiles()
	assert.Equal(t, []string{"logfile.log"}, files)
}

func TestRemoteReader_isAllowedType(t *testing.T) {
	t.Parallel()
	rr := &RemoteReader{}
	assert.True(t, rr.isAllowedType("test.log"))
	assert.True(t, rr.isAllowedType("test.txt"))
	assert.False(t, rr.isAllowedType("test.xml"))
}
