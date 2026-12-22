package resources_test

import (
	"encoding/json"
	"testing"

	"github.com/razorpay/razorpay-go/constants"
	"github.com/razorpay/razorpay-go/testutil"
	"github.com/stretchr/testify/assert"
)

const TestRefundID = "fake_refund_id"

func TestRefundAll(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.REFUND_URL
	teardown, fixture := testutil.StartMockServer(url, "refund_collection")
	defer teardown()
	body, err := testutil.Client.Refund.All(nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestRefundFetch(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.REFUND_URL + "/" + TestRefundID
	teardown, fixture := testutil.StartMockServer(url, "fake_refund")
	defer teardown()
	body, err := testutil.Client.Refund.Fetch(TestRefundID, nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestRefundCreate(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.REFUND_URL
	teardown, fixture := testutil.StartMockServer(url, "fake_refund")
	defer teardown()
	params := map[string]interface{}{
		"payment_id": TestPaymentID,
	}
	body, err := testutil.Client.Refund.Create(params, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestRefundUpdate(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.REFUND_URL + "/" + TestRefundID
	teardown, fixture := testutil.StartMockServer(url, "fake_refund")
	defer teardown()
	params := map[string]interface{}{
		"notes": map[string]interface{}{
			"notes_key_1": "Beam me up Scotty.",
			"notes_key_2": "Engage",
		},
	}
	body, err := testutil.Client.Refund.Update(TestRefundID, params, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}
