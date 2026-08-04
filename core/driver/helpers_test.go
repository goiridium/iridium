package driver_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	coreNet "github.com/iridiumgo/iridium/core/net"
)

type roomLookupModel struct {
	ID string
}

func TestGetModelFromRequestReturnsNotFoundForUnavailableRecord(t *testing.T) {
	rooms := []roomLookupModel{{ID: "1"}}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.SetPathValue("room", "9")

	_, _, err := driver.GetModelFromRequest(request, "room", slicedriver.NewSliceDriver(&rooms, nil))
	if got := coreNet.ErrorStatus(err); got != http.StatusNotFound {
		t.Fatalf("status = %d, want %d for an unavailable record", got, http.StatusNotFound)
	}
}
