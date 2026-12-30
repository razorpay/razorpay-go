package resources_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"

	utils "github.com/razorpay/razorpay-go/utils"
	"github.com/stretchr/testify/assert"
)

// forgeSignature computes the hex-encoded HMAC-SHA256 of body using key. It
// mimics an attacker who knows the body and the (mis)configured secret.
func forgeSignature(body, key string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(body))
	return hex.EncodeToString(h.Sum(nil))
}


func TestVerifyWebhookSignature(t *testing.T) {
	webhookbody := `{"entity":"event","account_id":"acc_HVFD0PFnHPAzKj","event":"payment.authorized","contains":["payment"],"payload":{"payment":{"entity":{"id":"pay_JUEM4c0pSLpFEW","entity":"payment","amount":12300,"currency":"INR","status":"authorized","order_id":"order_JUELuT6cFaHkvd","invoice_id":null,"international":false,"method":"netbanking","amount_refunded":0,"refund_status":null,"captured":false,"description":"#JUELZ1z1EC0pwi","card_id":null,"bank":"SBIN","wallet":null,"vpa":null,"email":"prathmesh.bijjargi@razorpay.com","contact":"+917411714931","notes":[],"fee":null,"tax":null,"error_code":null,"error_description":null,"error_source":null,"error_step":null,"error_reason":null,"acquirer_data":{"bank_transaction_id":"6416615"},"created_at":1652339804}}},"created_at":1652339806}`;
    signature := "ea962f3a2a8090aa14ef10fc178306edcb46ee7ccadae8afe2275cda26f3d2a6";
    secret := "123456";
	body := utils.VerifyWebhookSignature(webhookbody, signature, secret)
    assert.Equal(t, body, true)
}

func TestVerifySubscriptionSignature(t *testing.T) {
	params := map[string]interface{}{
		"razorpay_subscription_id": "sub_ID6MOhgkcoHj9I",
		"razorpay_payment_id": "pay_IDZNwZZFtnjyym",
    }

    signature := "601f383334975c714c91a7d97dd723eb56520318355863dcf3821c0d07a17693";
    secret := "EnLs21M47BllR3X8PSFtjtbd";
	body := utils.VerifySubscriptionSignature(params, signature, secret)
    assert.Equal(t, body, true)
}

func TestVerifyPaymentSignature(t *testing.T) {
	params := map[string]interface{}{
		"razorpay_order_id": "order_IEIaMR65cu6nz3",
		"razorpay_payment_id": "pay_IH4NVgf4Dreq1l",
    }

    signature := "0d4e745a1838664ad6c9c9902212a32d627d68e917290b0ad5f08ff4561bc50f";
    secret := "EnLs21M47BllR3X8PSFtjtbd";
	body := utils.VerifyPaymentSignature(params, signature, secret)
    assert.Equal(t, body, true)
}

func TestVerifyPaymentLinkSignature(t *testing.T) {
	params := map[string]interface{} {
		"payment_link_id": "plink_IH3cNucfVEgV68",
		"razorpay_payment_id": "pay_IH3d0ara9bSsjQ",
		"payment_link_reference_id": "TSsd1989",
		"payment_link_status": "paid",
	}

    signature := "07ae18789e35093e51d0a491eb9922646f3f82773547e5b0f67ee3f2d3bf7d5b";
    secret := "EnLs21M47BllR3X8PSFtjtbd";
	body := utils.VerifyPaymentLinkSignature(params, signature, secret)
    assert.Equal(t, body, true)
}

// Tests for invalid/edge case signatures

func TestVerifyWebhookSignature_InvalidSignature(t *testing.T) {
	webhookBody := `{"entity":"event","event":"payment.authorized"}`
	invalidSignature := "completely_wrong_signature_that_is_not_valid"
	secret := "test_secret_123"

	result := utils.VerifyWebhookSignature(webhookBody, invalidSignature, secret)
	assert.Equal(t, false, result, "Invalid signature should be rejected")
}

func TestVerifyWebhookSignature_WrongButValidHex(t *testing.T) {
	webhookBody := `{"entity":"event","event":"payment.authorized"}`
	// Valid hex string but wrong signature value
	wrongButValidHex := "aabbccddeeff00112233445566778899aabbccddeeff00112233445566778899"
	secret := "test_secret_123"

	result := utils.VerifyWebhookSignature(webhookBody, wrongButValidHex, secret)
	assert.Equal(t, false, result, "Wrong but valid hex signature should be rejected")
}

func TestVerifyWebhookSignature_TamperedSignature(t *testing.T) {
	webhookBody := `{"entity":"event","account_id":"acc_HVFD0PFnHPAzKj","event":"payment.authorized"}`
	// Valid signature but with last 2 characters changed
	tamperedSignature := "ea962f3a2a8090aa14ef10fc178306edcb46ee7ccadae8afe2275cda26f3d200"
	secret := "123456"

	result := utils.VerifyWebhookSignature(webhookBody, tamperedSignature, secret)
	assert.Equal(t, false, result, "Tampered signature should be rejected")
}

func TestVerifyWebhookSignature_EmptySecret(t *testing.T) {
	webhookBody := `{"entity":"event","event":"payment.authorized"}`
	signature := "some_signature"
	emptySecret := ""

	result := utils.VerifyWebhookSignature(webhookBody, signature, emptySecret)
	assert.Equal(t, false, result, "Empty secret should not validate random signature")
}

// TestVerifyWebhookSignature_EmptySecretForgery reproduces the fail-open bug:
// with an empty secret, an attacker can compute a valid empty-key HMAC over the
// body and forge a passing signature. Verification must fail closed instead.
func TestVerifyWebhookSignature_EmptySecretForgery(t *testing.T) {
	webhookBody := `{"entity":"event","event":"payment.authorized"}`
	emptySecret := ""
	forged := forgeSignature(webhookBody, emptySecret)

	result := utils.VerifyWebhookSignature(webhookBody, forged, emptySecret)
	assert.Equal(t, false, result, "Empty secret must reject even a correctly computed empty-key HMAC")
}

func TestVerifyPaymentSignature_EmptySecretForgery(t *testing.T) {
	params := map[string]interface{}{
		"razorpay_order_id":   "order_JUELuT6cFaHkvd",
		"razorpay_payment_id": "pay_JUEM4c0pSLpFEW",
	}
	payload := "order_JUELuT6cFaHkvd|pay_JUEM4c0pSLpFEW"
	forged := forgeSignature(payload, "")

	result := utils.VerifyPaymentSignature(params, forged, "")
	assert.Equal(t, false, result, "Empty secret must reject a forged payment signature")
}

func TestVerifyPaymentSignature_MissingField(t *testing.T) {
	params := map[string]interface{}{
		"razorpay_order_id": "order_JUELuT6cFaHkvd",
		// razorpay_payment_id intentionally omitted
	}
	// An attacker can observe the "<nil>" payload the old code would sign and
	// forge a matching signature; binding required fields must reject it.
	forged := forgeSignature("order_JUELuT6cFaHkvd|<nil>", "secret")

	result := utils.VerifyPaymentSignature(params, forged, "secret")
	assert.Equal(t, false, result, "Missing required field must fail closed")
}

// Backward compatibility: a json.Number field (a defined string type) must
// still verify against a genuine signature. The binding accepts any value whose
// underlying kind is string, so json.Number is bound to its string form.
func TestVerifyPaymentSignature_JSONNumberField(t *testing.T) {
	params := map[string]interface{}{
		"razorpay_order_id":   "order_JUELuT6cFaHkvd",
		"razorpay_payment_id": json.Number("12345"),
	}
	payload := "order_JUELuT6cFaHkvd|12345"
	validSig := forgeSignature(payload, "secret")

	result := utils.VerifyPaymentSignature(params, validSig, "secret")
	assert.Equal(t, true, result, "json.Number field must verify (backward compat)")
}

// Backward compatibility: a caller's defined string type must still verify.
func TestVerifyPaymentSignature_DefinedStringType(t *testing.T) {
	type PaymentID string
	params := map[string]interface{}{
		"razorpay_order_id":   "order_JUELuT6cFaHkvd",
		"razorpay_payment_id": PaymentID("pay_JUEM4c0pSLpFEW"),
	}
	payload := "order_JUELuT6cFaHkvd|pay_JUEM4c0pSLpFEW"
	validSig := forgeSignature(payload, "secret")

	result := utils.VerifyPaymentSignature(params, validSig, "secret")
	assert.Equal(t, true, result, "defined string type must verify (backward compat)")
}

// A typed nil pointer passes the `val == nil` guard but must still fail closed:
// it must not be stringified into the ambiguous "<nil>" payload.
func TestVerifyPaymentSignature_TypedNilPointer(t *testing.T) {
	var p *string // typed nil, non-nil interface
	params := map[string]interface{}{
		"razorpay_order_id":   "order_x",
		"razorpay_payment_id": p,
	}
	// Valid HMAC over the "<nil>" payload a naive fmt.Sprint would have signed.
	forged := forgeSignature("order_x|<nil>", "secret")

	result := utils.VerifyPaymentSignature(params, forged, "secret")
	assert.Equal(t, false, result, "Typed nil pointer must fail closed")
}

// A non-string-kind field (int, bool, struct, ...) must fail closed rather than
// being stringified and signed.
func TestVerifyPaymentSignature_NonStringKindRejected(t *testing.T) {
	params := map[string]interface{}{
		"razorpay_order_id":   "order_x",
		"razorpay_payment_id": 12345, // int, not a string kind
	}
	// Valid HMAC over the payload a naive fmt.Sprint would have signed.
	forged := forgeSignature("order_x|12345", "secret")

	result := utils.VerifyPaymentSignature(params, forged, "secret")
	assert.Equal(t, false, result, "Non-string-kind field must fail closed")
}

func TestVerifyPaymentLinkSignature_MissingField(t *testing.T) {
	params := map[string]interface{}{
		"payment_link_id":     "plink_123",
		"payment_link_status": "paid",
		"razorpay_payment_id": "pay_123",
		// payment_link_reference_id intentionally omitted
	}

	// Valid HMAC over the payload the old fmt.Sprint code would have signed
	// ("<nil>" for the missing field); only the binding guard rejects it.
	forged := forgeSignature("plink_123|<nil>|paid|pay_123", "secret")

	result := utils.VerifyPaymentLinkSignature(params, forged, "secret")
	assert.Equal(t, false, result, "Missing required field must fail closed")
}

func TestVerifyWebhookSignature_EmptyBody(t *testing.T) {
	emptyBody := ""
	signature := "invalid_sig"
	secret := "test_secret"

	result := utils.VerifyWebhookSignature(emptyBody, signature, secret)
	assert.Equal(t, false, result, "Empty body with invalid signature should be rejected")
}

func TestVerifyPaymentSignature_InvalidSignature(t *testing.T) {
	params := map[string]interface{}{
		"razorpay_order_id":   "order_test123",
		"razorpay_payment_id": "pay_test456",
	}
	invalidSignature := "invalid_signature_here"
	secret := "test_secret"

	result := utils.VerifyPaymentSignature(params, invalidSignature, secret)
	assert.Equal(t, false, result, "Invalid payment signature should be rejected")
}

func TestVerifySubscriptionSignature_InvalidSignature(t *testing.T) {
	params := map[string]interface{}{
		"razorpay_subscription_id": "sub_test123",
		"razorpay_payment_id":      "pay_test456",
	}
	invalidSignature := "invalid_signature_here"
	secret := "test_secret"

	result := utils.VerifySubscriptionSignature(params, invalidSignature, secret)
	assert.Equal(t, false, result, "Invalid subscription signature should be rejected")
}

func TestVerifyPaymentLinkSignature_InvalidSignature(t *testing.T) {
	params := map[string]interface{}{
		"payment_link_id":            "plink_test123",
		"razorpay_payment_id":        "pay_test456",
		"payment_link_reference_id":  "ref_test789",
		"payment_link_status":        "paid",
	}
	invalidSignature := "invalid_signature_here"
	secret := "test_secret"

	result := utils.VerifyPaymentLinkSignature(params, invalidSignature, secret)
	assert.Equal(t, false, result, "Invalid payment link signature should be rejected")
}

// Backward-compat: a legitimate payment-link callback with an empty
// payment_link_reference_id must still validate. The field is present but
// empty (not missing), so binding keeps it and the signed payload is correct.
func TestVerifyPaymentLinkSignature_EmptyReferenceID(t *testing.T) {
	params := map[string]interface{}{
		"payment_link_id":           "plink_IH3cNucfVEgV68",
		"payment_link_reference_id": "",
		"payment_link_status":       "paid",
		"razorpay_payment_id":       "pay_IH3d0ara9bSsjQ",
	}
	secret := "EnLs21M47BllR3X8PSFtjtbd"
	payload := "plink_IH3cNucfVEgV68||paid|pay_IH3d0ara9bSsjQ"
	validSig := forgeSignature(payload, secret) // genuine HMAC with the real secret

	result := utils.VerifyPaymentLinkSignature(params, validSig, secret)
	assert.Equal(t, true, result, "Empty reference_id is valid and must still verify")
}

// An empty signature must never validate, even with a correct secret.
func TestVerifyWebhookSignature_EmptySignature(t *testing.T) {
	result := utils.VerifyWebhookSignature(`{"a":1}`, "", "a_real_secret")
	assert.Equal(t, false, result, "Empty signature must be rejected")
}

// A nil field value must fail closed (distinct from a missing key).
func TestVerifyPaymentSignature_NilField(t *testing.T) {
	params := map[string]interface{}{
		"razorpay_order_id":   "order_x",
		"razorpay_payment_id": nil,
	}
	// Valid HMAC over the old "<nil>" payload; only the nil guard rejects it.
	forged := forgeSignature("order_x|<nil>", "secret")
	result := utils.VerifyPaymentSignature(params, forged, "secret")
	assert.Equal(t, false, result, "Nil required field must fail closed")
}

// Subscription helper: missing field must fail closed.
func TestVerifySubscriptionSignature_MissingField(t *testing.T) {
	params := map[string]interface{}{
		"razorpay_payment_id": "pay_test456",
		// razorpay_subscription_id omitted
	}
	// Valid HMAC over the old "<nil>" payload; only the binding guard rejects it.
	forged := forgeSignature("pay_test456|<nil>", "secret")
	result := utils.VerifySubscriptionSignature(params, forged, "secret")
	assert.Equal(t, false, result, "Missing subscription field must fail closed")
}

// Subscription helper: empty secret forgery must fail closed.
func TestVerifySubscriptionSignature_EmptySecretForgery(t *testing.T) {
	params := map[string]interface{}{
		"razorpay_payment_id":      "pay_test456",
		"razorpay_subscription_id": "sub_test123",
	}
	forged := forgeSignature("pay_test456|sub_test123", "")
	result := utils.VerifySubscriptionSignature(params, forged, "")
	assert.Equal(t, false, result, "Empty secret must reject a forged subscription signature")
}

// Signature confusion (#14580): a field value that itself contains the "|"
// separator must fail closed. Otherwise distinct field tuples could collapse to
// the same concatenated payload and share one valid signature. Here the forged
// signature is valid HMAC over the ambiguous payload "a|order_x|pay_y", which an
// attacker constructs by moving the "|" boundary; the binding guard must reject
// the delimiter-carrying field before any signature check.
func TestVerifyPaymentSignature_SeparatorInFieldFailsClosed(t *testing.T) {
	params := map[string]interface{}{
		"razorpay_order_id":   "a|order_x",
		"razorpay_payment_id": "pay_y",
	}
	forged := forgeSignature("a|order_x|pay_y", "secret")
	result := utils.VerifyPaymentSignature(params, forged, "secret")
	assert.Equal(t, false, result, "A field containing the separator must fail closed")
}

// Same guard for the multi-field payment-link payload.
func TestVerifyPaymentLinkSignature_SeparatorInFieldFailsClosed(t *testing.T) {
	params := map[string]interface{}{
		"payment_link_id":           "plink_1|evil",
		"payment_link_reference_id": "ref",
		"payment_link_status":       "paid",
		"razorpay_payment_id":       "pay_1",
	}
	forged := forgeSignature("plink_1|evil|ref|paid|pay_1", "secret")
	result := utils.VerifyPaymentLinkSignature(params, forged, "secret")
	assert.Equal(t, false, result, "A field containing the separator must fail closed")
}
