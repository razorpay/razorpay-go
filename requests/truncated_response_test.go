package requests

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSuccessfulResponseReadError(t *testing.T) {
	for _, tc := range []struct {
		name, body     string
		declaredLength int
		wantErr        bool
	}{
		{"truncated_empty", "", 20, true},
		{"truncated_two_bytes", "{}", 20, true},
		{"truncated_other", `{"id":`, 20, true},
		{"complete_empty", "", 0, false},
		{"complete_empty_object", "{}", 2, false},
		{"complete_payment", `{"id":"pay_test"}`, 17, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", fmt.Sprint(tc.declaredLength))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			req, err := http.NewRequest(http.MethodGet, server.URL, nil)
			if err != nil {
				t.Fatal(err)
			}
			client := Request{HTTPClient: server.Client()}
			result, err := client.doRequestResponse(req)
			t.Logf("payload=%q declared=%d result=%v err=%v", tc.body, tc.declaredLength, result, err)
			if tc.wantErr {
				if !errors.Is(err, io.ErrUnexpectedEOF) || result != nil {
					t.Errorf("want nil result and unexpected EOF, got %v, %v", result, err)
				}
			} else if err != nil || result == nil {
				t.Errorf("want successful result, got %v, %v", result, err)
			}
			if tc.name == "complete_payment" && result["id"] != "pay_test" {
				t.Errorf("payment ID lost: %v", result)
			}
		})
	}
}
