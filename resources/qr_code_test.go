package resources_test

import (
	"encoding/json"
	"testing"

	"github.com/razorpay/razorpay-go/constants"
	"github.com/razorpay/razorpay-go/testutil"
	"github.com/stretchr/testify/assert"
)

const TestQrCodeID = "qr_code_id"

func TestQrCodeAll(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.QRCODE_URL
	teardown, fixture := testutil.StartMockServer(url, "qr_code_collection")
	defer teardown()
	body, err := testutil.Client.QrCode.All(nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestQrCodeFetch(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.QRCODE_URL + "/" + TestQrCodeID
	teardown, fixture := testutil.StartMockServer(url, "fake_qr_code")
	defer teardown()
	body, err := testutil.Client.QrCode.Fetch(TestQrCodeID, nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestQrCodeFetchPayments(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.QRCODE_URL + "/" + TestQrCodeID + "/payments"
	teardown, fixture := testutil.StartMockServer(url, "fake_qr_code_payments")
	defer teardown()
	body, err := testutil.Client.QrCode.FetchPayments(TestQrCodeID, nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestQrCodeClose(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.QRCODE_URL + "/" + TestQrCodeID + "/close"
	teardown, fixture := testutil.StartMockServer(url, "fake_qr_code_payments")
	defer teardown()
	body, err := testutil.Client.QrCode.Close(TestQrCodeID, nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestQrCodeCreate(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.QRCODE_URL
	teardown, fixture := testutil.StartMockServer(url, "fake_qr_code")
	defer teardown()
	data := map[string]interface{}{
		"type":           "upi_qr",
		"name":           "Store_1",
		"usage":          "single_use",
		"fixed_amount":   true,
		"payment_amount": 300,
		"description":    "For Store 1",
		"customer_id":    "cust_JFz35u2L3c6KJl",
	}
	body, err := testutil.Client.QrCode.Create(data, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}
