package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"strings"
)

// signatureFieldSeparator is the delimiter used to join the individual fields
// of a signable payload. It must match the separator Razorpay uses server-side
// when it generates the signature.
const signatureFieldSeparator = "|"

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

	payload := paymentID + signatureFieldSeparator + subscriptionID

	isValid := VerifySignature([]byte(payload), webhookSignature, webhookSecret)

	return isValid
}

func VerifyPaymentSignature(queryParams map[string]interface{}, webhookSignature string, webhookSecret string) bool {

	orderID, ok1 := bindSignatureField(queryParams, "razorpay_order_id")
	paymentID, ok2 := bindSignatureField(queryParams, "razorpay_payment_id")
	if !ok1 || !ok2 {
		return false
	}

	payload := orderID + signatureFieldSeparator + paymentID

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

	payload := paymentLinkID + signatureFieldSeparator + referenceID + signatureFieldSeparator + status + signatureFieldSeparator + paymentID

	isValid := VerifySignature([]byte(payload), webhookSignature, webhookSecret)

	return isValid
}

// bindSignatureField extracts a required field from the query params and binds
// it to its string value. It accepts only values whose underlying kind is
// string (a plain string or a defined string type), so callers fail closed on
// anything else — a missing key, an untyped nil, a typed nil pointer, or a
// non-string type such as an int, bool or struct — rather than signing an
// ambiguous payload (for example the literal "<nil>").
//
// It also rejects any value that itself contains the field separator. Because
// the signable payload is built by joining fields with that separator, a value
// containing it would make the concatenation ambiguous: distinct field tuples
// could collapse to the same payload and share a valid signature (signature
// confusion). Legitimate Razorpay identifiers never contain the separator, so
// failing closed here removes the ambiguity without changing the wire format.
func bindSignatureField(queryParams map[string]interface{}, key string) (string, bool) {
	val, ok := queryParams[key]
	if !ok || val == nil {
		return "", false
	}
	rv := reflect.ValueOf(val)
	if rv.Kind() != reflect.String {
		return "", false
	}
	s := rv.String()
	if strings.Contains(s, signatureFieldSeparator) {
		return "", false
	}
	return s, true
}

func VerifySignature(body []byte, signature string, key string) bool {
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
