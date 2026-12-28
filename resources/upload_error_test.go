package resources_test

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	razorpay "github.com/razorpay/razorpay-go"
	"github.com/razorpay/razorpay-go/requests"
)

type uploadTransport func(*http.Request) (*http.Response, error)

func (f uploadTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

// Run each case in a subprocess: a regression to log.Fatal must fail a
// test rather than terminate the entire resources test binary.
func TestDocumentUploadErrors(t *testing.T) {
	const child = "RAZORPAY_TEST_UPLOAD_CASE"
	const input = "RAZORPAY_TEST_UPLOAD_INPUT"
	const content = "test document contents"
	if value := os.Getenv(child); value != "" {
		method, scenario, ok := strings.Cut(value, "/")
		if !ok {
			t.Fatal("invalid test case")
		}
		client := razorpay.NewClient("fake_key", "fake_secret")
		calls := 0
		client.HTTPClient.Transport = uploadTransport(func(r *http.Request) (*http.Response, error) {
			calls++
			if scenario != "valid" {
				t.Error("invalid upload reached transport")
			}
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			reader, err := r.MultipartReader()
			if err != nil {
				return nil, err
			}
			parts := map[string]string{}
			for {
				part, err := reader.NextPart()
				if err == io.EOF {
					break
				}
				if err != nil {
					return nil, err
				}
				data, err := io.ReadAll(part)
				if err != nil {
					return nil, err
				}
				parts[part.FormName()] = string(data)
				if part.FormName() == "file" && part.FileName() != "document.txt" {
					t.Errorf("filename = %q", part.FileName())
				}
			}
			if len(parts) != 2 || parts["file"] != content || parts["purpose"] != "dispute_evidence" {
				t.Errorf("unexpected multipart fields: %v", parts)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"id":"doc_test"}`)),
				Header:     make(http.Header),
			}, nil
		})
		params := requests.FileUploadParams{Fields: map[string]string{"purpose": "dispute_evidence"}}
		if scenario != "nil" {
			file, err := os.Open(os.Getenv(input))
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			params.File = file
			if scenario == "closed" {
				if err := file.Close(); err != nil {
					t.Fatal(err)
				}
			}
		}
		if scenario == "invalid-url" {
			client.BaseURL = "://invalid"
		}
		var result map[string]interface{}
		var err error
		switch method {
		case "document":
			result, err = client.Document.Create(params, nil)
		case "account":
			result, err = client.Account.UploadAccountDoc("acc_test", params, nil)
		case "stakeholder":
			result, err = client.Stakeholder.UploadStakeholderDoc("acc_test", "stake_test", params, nil)
		default:
			t.Fatal("unknown upload method")
		}
		if scenario == "valid" {
			if err != nil || result["id"] != "doc_test" || calls != 1 {
				t.Fatalf("valid upload: result=%v err=%v calls=%d", result, err, calls)
			}
			if _, err := params.File.Stat(); err != nil {
				t.Fatalf("caller-owned file was closed: %v", err)
			}
			return
		}
		if err == nil || result != nil || calls != 0 {
			t.Fatalf("failed upload: result=%v err=%v calls=%d", result, err, calls)
		}
		if scenario == "closed" && !errors.Is(err, os.ErrClosed) {
			t.Errorf("closed-file error lost: %v", err)
		}
		if scenario == "invalid-url" {
			var parseError *url.Error
			if !errors.As(err, &parseError) {
				t.Errorf("URL parse error lost: %v", err)
			}
		}
		return
	}

	path := filepath.Join(t.TempDir(), "document.txt")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"document", "account", "stakeholder"} {
		for _, scenario := range []string{"nil", "closed", "invalid-url", "valid"} {
			name := fmt.Sprintf("%s/%s", method, scenario)
			t.Run(name, func(t *testing.T) {
				cmd := exec.Command(os.Args[0], "-test.run=^TestDocumentUploadErrors$")
				cmd.Env = append(os.Environ(), child+"="+name, input+"="+path)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("upload subprocess failed: %v\n%s", err, out)
				}
			})
		}
	}
}
