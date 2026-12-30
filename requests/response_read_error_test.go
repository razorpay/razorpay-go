package requests

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// failingBody returns some bytes and then fails, the way a connection reset in
// the middle of a response body behaves.
type failingBody struct {
	reader io.Reader
	failed bool
}

func (b *failingBody) Read(p []byte) (int, error) {
	if b.failed {
		return 0, errors.New("connection reset by peer")
	}
	n, err := b.reader.Read(p)
	if err == io.EOF {
		b.failed = true
		return n, nil
	}
	return n, err
}

func (b *failingBody) Close() error { return nil }

// A body that fails partway used to be reported as an empty successful response,
// because the read error was checked after the empty-body shortcut.
func TestResponseReadErrorIsNotSwallowed(t *testing.T) {
	response := &http.Response{
		StatusCode: http.StatusOK,
		Body:       &failingBody{reader: strings.NewReader("")},
		Header:     make(http.Header),
	}

	resp, err := processResponse(response)
	if err == nil {
		t.Fatalf("expected the read error to be returned, got response %#v", resp)
	}
}
