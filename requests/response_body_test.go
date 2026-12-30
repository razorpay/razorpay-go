package requests

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/razorpay/razorpay-go/errors"
)

type trackingBody struct {
	closed bool
	body   io.Reader
}

func (b *trackingBody) Read(p []byte) (int, error) { return b.body.Read(p) }

func (b *trackingBody) Close() error {
	b.closed = true
	return nil
}

type stubTransport struct {
	response *http.Response
}

func (s *stubTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return s.response, nil
}

func newStubRequest(t *testing.T, statusCode int, payload string) (*Request, *trackingBody) {
	t.Helper()
	body := &trackingBody{body: strings.NewReader(payload)}
	response := &http.Response{
		StatusCode: statusCode,
		Body:       body,
		Header:     make(http.Header),
	}
	return &Request{
		BaseURL:    "https://api.razorpay.com/v1",
		HTTPClient: &http.Client{Transport: &stubTransport{response: response}},
		Headers:    map[string]string{},
	}, body
}

func TestErrorResponseBodyIsClosed(t *testing.T) {
	// The fixture uses the field RZPErrorJSON decodes, so the error type is
	// meaningful: a 500 must surface as a ServerError, not a BadRequestError.
	request, body := newStubRequest(t, http.StatusInternalServerError,
		`{"error":{"internal_error_code":"SERVER_ERROR","description":"boom"}}`)

	_, err := request.Get("/payments", nil, nil)
	if err == nil {
		t.Fatal("expected an error for a 500 response")
	}
	if _, ok := err.(*errors.ServerError); !ok {
		t.Fatalf("expected *errors.ServerError, got %T", err)
	}
	if !body.closed {
		t.Fatal("response body was not closed on the error path")
	}
}

func TestSuccessResponseBodyIsClosed(t *testing.T) {
	request, body := newStubRequest(t, http.StatusOK, `{"id":"pay_1"}`)

	if _, err := request.Get("/payments", nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !body.closed {
		t.Fatal("response body was not closed on the success path")
	}
}
