package resources_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/razorpay/razorpay-go/constants"
	"github.com/razorpay/razorpay-go/testutil"
	"github.com/stretchr/testify/assert"
)

const TestAddonID = "ao_8sg8LU73Y3ieav"

func TestFetchAddon(t *testing.T) {
	url := fmt.Sprintf("/%s%s/%s", constants.VERSION_V1, constants.ADDON_URL, TestAddonID)
	teardown, fixture := testutil.StartMockServer(url, "fake_addon")
	defer teardown()
	body, err := testutil.Client.Addon.Fetch(TestAddonID, nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestAddonDelete(t *testing.T) {
	url := fmt.Sprintf("/%s%s/%s", constants.VERSION_V1, constants.ADDON_URL, TestAddonID)
	teardown, fixture := testutil.StartMockServer(url, "fake_addon")
	defer teardown()
	body, err := testutil.Client.Addon.Delete(TestAddonID, nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}

func TestAddonAll(t *testing.T) {
	url := fmt.Sprintf("/%s%s", constants.VERSION_V1, constants.ADDON_URL)
	teardown, fixture := testutil.StartMockServer(url, "addon_collection")
	defer teardown()
	body, err := testutil.Client.Addon.All(nil, nil)
	jsonByteArray, _ := json.Marshal(body)
	assert.Equal(t, err, nil)
	testutil.TestResponse(jsonByteArray, []byte(fixture), t)
}