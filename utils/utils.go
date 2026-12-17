package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	razorpay "github.com/razorpay/razorpay-go"
)

var (
	//Mux ...
	mux *http.ServeMux
	//Server ...
	server *httptest.Server
	//Client ...
	Client *razorpay.Client
)

const (
	//TestAccessKey ...
	TestAccessKey = "fake_key"
	//TestAccessSecret ...
	TestAccessSecret = "fake_secret"
)

func testSetup() func() {
	mux = http.NewServeMux()
	server = httptest.NewServer(mux)
	Client = razorpay.NewClient(TestAccessKey, TestAccessSecret)
	Client.Request.BaseURL = server.URL

	return func() {
		server.Close()
	}
}

func getFixture(path string) string {
	filepath := path + ".json"
	b, err := os.ReadFile("../testdata/" + filepath)
	if err != nil {
		panic(err)
	}
	// Remove newlines and extra spaces
	return strings.Replace(strings.Replace(string(b), "\n", "", -1), " ", "", -1)
}

func jsonCompare(b1, b2 []byte) (bool, error) {
	var o1, o2 interface{}
	err := json.Unmarshal(b1, &o1)
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(b2, &o2)
	if err != nil {
		return false, err
	}
	return reflect.DeepEqual(o1, o2), nil
}

// TestResponse ...
func TestResponse(jsonBodyByteArray []byte, fixtureByteArray []byte, t *testing.T) {
	status, err := jsonCompare(fixtureByteArray, jsonBodyByteArray)
	if err == nil {
		assert.Equal(t, status, true)
	} else {
		panic(err.Error())
	}
}

// StartMockServer ...
func StartMockServer(url string, fixtureName string) (func(), string) {
	teardown := testSetup()
	fixture := getFixture(fixtureName)
	mux.HandleFunc(url, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, fixture)
	})
	return teardown, fixture
}

// Validate webhooks
func VerifyWebhookSignature(requestBody string, webhookSignature string, webhookSecret string) bool {
	body := []byte(requestBody)

	isValid := VerifySignature(body, webhookSignature, webhookSecret)

	return isValid
}

func VerifySubscriptionSignature(queryParams map[string]interface{}, webhookSignature string, webhookSecret string) bool {

	paymentID, ok1 := bindSignatureField(queryParams, "razorpay_payment_id")
	subscriptionID, ok2 := bindSignatureField(queryParams, "razorpay_subscription_id")
	if !ok1 || !ok2 {
		return false
	}

	payload := paymentID + "|" + subscriptionID

	isValid := VerifySignature([]byte(payload), webhookSignature, webhookSecret)

	return isValid
}

func VerifyPaymentSignature(queryParams map[string]interface{}, webhookSignature string, webhookSecret string) bool {

	orderID, ok1 := bindSignatureField(queryParams, "razorpay_order_id")
	paymentID, ok2 := bindSignatureField(queryParams, "razorpay_payment_id")
	if !ok1 || !ok2 {
		return false
	}

	payload := orderID + "|" + paymentID

	isValid := VerifySignature([]byte(payload), webhookSignature, webhookSecret)

	return isValid
}

func VerifyPaymentLinkSignature(queryParams map[string]interface{}, webhookSignature string, webhookSecret string) bool {

	paymentLinkID, ok1 := bindSignatureField(queryParams, "payment_link_id")
	referenceID, ok2 := bindSignatureField(queryParams, "payment_link_reference_id")
	status, ok3 := bindSignatureField(queryParams, "payment_link_status")
	paymentID, ok4 := bindSignatureField(queryParams, "razorpay_payment_id")
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return false
	}

	payload := paymentLinkID + "|" + referenceID + "|" + status + "|" + paymentID

	isValid := VerifySignature([]byte(payload), webhookSignature, webhookSecret)

	return isValid
}

// bindSignatureField extracts a required field from the query params and binds
// it to a string. It returns ok=false when the field is missing, nil, or not a
// string, so callers fail closed instead of signing an ambiguous payload (for
// example a missing field rendered as the literal "<nil>").
func bindSignatureField(queryParams map[string]interface{}, key string) (string, bool) {
	val, ok := queryParams[key]
	if !ok || val == nil {
		return "", false
	}
	str, ok := val.(string)
	if !ok {
		return "", false
	}
	return str, true
}

func VerifySignature(body []byte, signature string, key string) bool {
	// Fail closed: an empty secret must never validate any signature.
	// HMAC accepts an empty key and produces a deterministic, publicly
	// computable digest, so without this guard an attacker who knows the
	// body could forge a signature whenever the secret is misconfigured.
	if key == "" {
		return false
	}

	// An empty signature can never be valid.
	if signature == "" {
		return false
	}

	h := hmac.New(sha256.New, []byte(key))
	h.Write(body)
	expectedSignature := h.Sum(nil)

	// Decode the provided signature from hex
	signatureBytes, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}

	// Use constant-time comparison to prevent timing attacks
	return hmac.Equal(expectedSignature, signatureBytes)
}
