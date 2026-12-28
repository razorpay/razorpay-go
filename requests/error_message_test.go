package requests

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/razorpay/razorpay-go/errors"
)

// An error response without a decodable body used to produce an error with an
// empty message, so callers had to test the message instead of the error.
func TestErrorResponseWithoutBodyReportsStatusCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	req := &Request{
		Auth:       Auth{Key: "key", Secret: "secret"},
		HTTPClient: srv.Client(),
		BaseURL:    srv.URL,
	}

	_, err := req.Get("/v1/customers/cust_1", nil, nil)
	if err == nil {
		t.Fatal("expected an error for a 500 response")
	}
	if strings.TrimSpace(err.Error()) == "" {
		t.Fatalf("error message is empty: %#v", err)
	}
	if !strings.Contains(err.Error(), "500") {
		t.Fatalf("error message does not report the status code: %q", err.Error())
	}
}

func TestErrorResponseWithBodyKeepsDescription(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":"BAD_REQUEST_ERROR","description":"The id is invalid","internal_error_code":"BAD_REQUEST_ERROR"}}`))
	}))
	defer srv.Close()

	req := &Request{
		Auth:       Auth{Key: "key", Secret: "secret"},
		HTTPClient: srv.Client(),
		BaseURL:    srv.URL,
	}

	_, err := req.Get("/v1/customers/cust_1", nil, nil)
	if err == nil {
		t.Fatal("expected an error for a 400 response")
	}
	if !strings.Contains(err.Error(), "The id is invalid") {
		t.Fatalf("error message lost the API description: %q", err.Error())
	}
}

// A bodyless error response has no internal error code, so the status code has
// to decide the error type. A failing server must not be reported as a client error.
func TestErrorResponseWithoutBodyMapsStatusToErrorType(t *testing.T) {
	testCases := []struct {
		statusCode int
		check      func(error) bool
		expected   string
	}{
		{http.StatusInternalServerError, isServerError, "ServerError"},
		{http.StatusBadGateway, isGatewayError, "GatewayError"},
		{http.StatusServiceUnavailable, isGatewayError, "GatewayError"},
		{http.StatusGatewayTimeout, isGatewayError, "GatewayError"},
		{http.StatusBadRequest, isBadRequestError, "BadRequestError"},
	}

	for _, tc := range testCases {
		t.Run(http.StatusText(tc.statusCode), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.statusCode)
			}))
			defer srv.Close()

			req := &Request{
				Auth:       Auth{Key: "key", Secret: "secret"},
				HTTPClient: srv.Client(),
				BaseURL:    srv.URL,
			}

			_, err := req.Get("/v1/customers/cust_1", nil, nil)
			if err == nil {
				t.Fatalf("expected an error for a %d response", tc.statusCode)
			}
			if !tc.check(err) {
				t.Fatalf("expected %s, got %T (%v)", tc.expected, err, err)
			}
		})
	}
}

func isServerError(err error) bool {
	_, ok := err.(*errors.ServerError)
	return ok
}

func isGatewayError(err error) bool {
	_, ok := err.(*errors.GatewayError)
	return ok
}

func isBadRequestError(err error) bool {
	_, ok := err.(*errors.BadRequestError)
	return ok
}

type trackingBody struct {
	reader  io.Reader
	closed  bool
	onClose func()
}

func (b *trackingBody) Read(p []byte) (int, error) { return b.reader.Read(p) }

func (b *trackingBody) Close() error {
	b.closed = true
	if b.onClose != nil {
		b.onClose()
	}
	return nil
}

type staticTransport struct {
	statusCode int
	body       *trackingBody
}

func (t *staticTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: t.statusCode,
		Body:       t.body,
		Header:     make(http.Header),
	}, nil
}

// The error path reads the response body, so it has to close it: a server that
// keeps answering with errors would otherwise leak a connection per request.
func TestErrorResponseClosesBody(t *testing.T) {
	body := &trackingBody{reader: strings.NewReader("")}
	req := &Request{
		Auth:       Auth{Key: "key", Secret: "secret"},
		HTTPClient: &http.Client{Transport: &staticTransport{statusCode: http.StatusInternalServerError, body: body}},
		BaseURL:    "https://api.razorpay.com",
	}

	_, err := req.Get("/v1/customers/cust_1", nil, nil)
	if err == nil {
		t.Fatal("expected an error for a 500 response")
	}
	if !body.closed {
		t.Fatal("response body was not closed on the error path")
	}
}
