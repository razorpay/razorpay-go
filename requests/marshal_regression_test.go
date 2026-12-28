package requests

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strings"
	"testing"
)

type marshalRegressionTransport struct {
	calls int
	body  string
}

func (m *marshalRegressionTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	m.calls++
	b, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	m.body = string(b)
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("{}")), Header: make(http.Header)}, nil
}

func TestMutationRejectsUnencodablePayload(t *testing.T) {
	for _, method := range []string{"POST", "PATCH", "PUT"} {
		for _, tc := range []struct {
			name  string
			value interface{}
		}{
			{"unsupported_type", make(chan int)},
			{"nonfinite_number", math.NaN()},
		} {
			t.Run(method+"/"+tc.name, func(t *testing.T) {
				tr := &marshalRegressionTransport{}
				r := &Request{BaseURL: "http://localhost", HTTPClient: &http.Client{Transport: tr}}
				var err error
				payload := map[string]interface{}{"amount": tc.value}
				switch method {
				case "POST":
					_, err = r.Post("/v1/orders", payload, nil)
				case "PATCH":
					_, err = r.Patch("/v1/orders/test", payload, nil)
				case "PUT":
					_, err = r.Put("/v1/orders/test", payload, nil)
				}
				var typ *json.UnsupportedTypeError
				var val *json.UnsupportedValueError
				if !errors.As(err, &typ) && !errors.As(err, &val) {
					t.Errorf("expected JSON encoding error, got %v", err)
				}
				if tr.calls != 0 {
					t.Errorf("unexpected HTTP requests: %d, body=%q", tr.calls, tr.body)
				}
			})
		}
	}
}

func TestMutationEncodablePayload(t *testing.T) {
	for _, method := range []string{"POST", "PATCH", "PUT"} {
		t.Run(method, func(t *testing.T) {
			tr := &marshalRegressionTransport{}
			r := &Request{BaseURL: "http://localhost", HTTPClient: &http.Client{Transport: tr}}
			payload := map[string]interface{}{"amount": 100}
			var err error
			switch method {
			case "POST":
				_, err = r.Post("/v1/orders", payload, nil)
			case "PATCH":
				_, err = r.Patch("/v1/orders/test", payload, nil)
			case "PUT":
				_, err = r.Put("/v1/orders/test", payload, nil)
			}
			if err != nil || tr.calls != 1 || tr.body != "{\"amount\":100}" {
				t.Errorf("err=%v calls=%d body=%q", err, tr.calls, tr.body)
			}
		})
	}
}
