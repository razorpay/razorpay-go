package resources_test

import (
	"encoding/json"
	"testing"

	"github.com/razorpay/razorpay-go/constants"
	"github.com/razorpay/razorpay-go/testutil"
	"github.com/stretchr/testify/assert"
)

const TestCardID = "fake_card_id"

func TestCardFetch(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.CARD_URL + "/" + TestCardID
	teardown, fixture := testutil.StartMockServer(url, "fake_card")
	defer teardown()
	body, err := testutil.Client.Card.Fetch(TestCardID, nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestCardRequestCardReference(t *testing.T) {
	url := "/" + constants.VERSION_V1 + constants.CARD_URL + "/fingerprints"
	teardown, fixture := testutil.StartMockServer(url, "fake_card_reference")
	defer teardown()
	data := map[string]interface{}{
		"number": "4854980604708430",
	}
	body, err := testutil.Client.Card.RequestCardReference(data, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}