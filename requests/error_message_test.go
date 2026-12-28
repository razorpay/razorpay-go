package requests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
