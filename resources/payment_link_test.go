package resources_test

import (
	"encoding/json"
	"testing"

	"github.com/razorpay/razorpay-go/constants"
	"github.com/razorpay/razorpay-go/testutil"
	"github.com/stretchr/testify/assert"
)

const TestPaymentLinkID = "payment_id"

func TestPaymentLinkAll(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.PaymentLink_URL
	teardown, fixture := testutil.StartMockServer(url, "paymentlink_collection")
	defer teardown()
	body, err := testutil.Client.PaymentLink.All(nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestPaymentLinkFetch(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.PaymentLink_URL + "/" + TestPaymentLinkID
	teardown, fixture := testutil.StartMockServer(url, "paymentlink_collection")
	defer teardown()
	body, err := testutil.Client.PaymentLink.Fetch(TestPaymentLinkID, nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestPaymentLinkCreate(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.PaymentLink_URL
	teardown, fixture := testutil.StartMockServer(url, "fake_paymentlink")
	defer teardown()
	line_item := map[string]interface{}{
		"name":   "name",
		"amount": 1000,
	}
	lineItems := []map[string]interface{}{line_item}
	data := map[string]interface{}{
		"type":        "link",
		"decsription": "test",
		"line_items":  lineItems,
	}
	body, err := testutil.Client.PaymentLink.Create(data, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestPaymentLinkCancel(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.PaymentLink_URL + "/" + TestPaymentLinkID + "/cancel"
	teardown, fixture := testutil.StartMockServer(url, "fake_paymentlink")
	defer teardown()
	body, err := testutil.Client.PaymentLink.Cancel(TestPaymentLinkID, nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestPaymentLinkNotifyBy(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.PaymentLink_URL + "/" + TestPaymentLinkID + "/notify_by/email"
	teardown, fixture := testutil.StartMockServer(url, "fake_paymentlink")
	defer teardown()
	body, err := testutil.Client.PaymentLink.NotifyBy(TestPaymentLinkID, "email", nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestPaymentLinkUpdate(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.PaymentLink_URL + "/" + TestPaymentLinkID
	teardown, fixture := testutil.StartMockServer(url, "fake_paymentlink")
	defer teardown()
	data := map[string]interface{}{
		"reference_id":    "TS35",
		"expire_by":       1653347540,
		"reminder_enable": false,
		"notes": map[string]interface{}{
			"policy_name": "Jeevan Saral",
		},
	}
	body, err := testutil.Client.PaymentLink.Update(TestPaymentLinkID, data, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}