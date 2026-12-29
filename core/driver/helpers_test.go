package driver_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	coreNet "github.com/goiridium/iridium/core/net"
)

type roomLookupModel struct {
	ID string
}

type failingRooms struct {
	driver.IDriver[roomLookupModel]
	err error
}

func (d failingRooms) FindByID(context.Context, string, ...string) (*roomLookupModel, error) {
	return nil, d.err
}

type refusedLookup struct{}

func (refusedLookup) Error() string   { return "not your room" }
func (refusedLookup) HTTPStatus() int { return http.StatusForbidden }

// Every failed lookup answered 404, so a query the database refused read as a
// record that doesn't exist, on a page that did.
func TestOnlyAMissingRecordAnswersNotFound(t *testing.T) {
	for name, c := range map[string]struct {
		err     error
		status  int
		message string
	}{
		"no such record":         {fmt.Errorf("room 9 %w", driver.ErrNotFound), http.StatusNotFound, "errors.record_gone"},
		"no record and no error": {nil, http.StatusNotFound, "errors.record_gone"},
		"a query that failed":    {errors.New("connection refused"), http.StatusInternalServerError, "errors.internal"},
		"an error with a status": {refusedLookup{}, http.StatusForbidden, "errors.internal"},
	} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.SetPathValue("room", "9")
			_, _, err := driver.GetModelFromRequest(request, "room", failingRooms{err: c.err})
			if got := coreNet.ErrorStatus(err); got != c.status {
				t.Errorf("status = %d, want %d", got, c.status)
			}
			if got := coreNet.ErrorTranslationKey(err); got != c.message {
				t.Errorf("message = %q, want %q", got, c.message)
			}
			if c.err != nil && !errors.Is(err, c.err) {
				t.Errorf("%v doesn't wrap the driver's error", err)
			}
		})
	}
}

func TestGetModelFromRequestReturnsNotFoundForUnavailableRecord(t *testing.T) {
	rooms := []roomLookupModel{{ID: "1"}}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.SetPathValue("room", "9")

	_, _, err := driver.GetModelFromRequest(request, "room", slicedriver.New(&rooms, nil))
	if got := coreNet.ErrorStatus(err); got != http.StatusNotFound {
		t.Fatalf("status = %d, want %d for an unavailable record", got, http.StatusNotFound)
	}
}
