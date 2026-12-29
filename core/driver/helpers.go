package driver

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/report"
)

// RecordLookupError reports that a route-selected record is unavailable: it
// doesn't exist, or looking it up failed (Missing). The record value is
// deliberately omitted from the public error.
type RecordLookupError struct {
	Param string
	Err   error
}

func (e *RecordLookupError) Error() string {
	return fmt.Sprintf("record for route parameter %q is unavailable", e.Param)
}

func (e *RecordLookupError) Unwrap() error { return e.Err }

// Missing reports whether the lookup found no such record (the driver
// returned ErrNotFound, or no record and no error), rather than failed.
func (e *RecordLookupError) Missing() bool {
	return e.Err == nil || errors.Is(e.Err, ErrNotFound)
}

// HTTPStatus answers a request for a record that doesn't exist with 404. A
// lookup that failed (a query the database refused) says nothing of the
// record: it is a server error, unless Err declares another status.
func (e *RecordLookupError) HTTPStatus() int {
	if e.Missing() {
		return http.StatusNotFound
	}
	return report.Status(e.Err)
}

// TranslationKey is the message a request for a record that doesn't exist is
// answered with: the page it came from is still there, so it isn't "Page not
// found". A failed lookup leaves the message to its status.
func (e *RecordLookupError) TranslationKey() string {
	if e.Missing() {
		return "errors.record_gone"
	}
	return ""
}

// TODO - there could be usages of there where we are not providing relationships and need to...
// Or need to instruct users to do a preload/join manually.
func GetModelFromRequest[T core.Model](r *http.Request, recordParam string, driver IDriver[T], relationships ...string) (*T, string, error) {
	if recordParam == "" {
		return nil, "", errors.New("record route parameter is empty")
	}
	id := r.PathValue(recordParam)
	if id == "" {
		logger.Debug("record parameter %q was not found in the request path", recordParam)
		return nil, id, nil
	}
	if driver == nil {
		logger.Debug("record parameter %q is present but no driver was configured", recordParam)
		return nil, id, nil
	}
	memo, key := requestRecordMemo(r, recordParam, id, driver, relationships)
	if memo != nil {
		if found, ok := loadMemoRecord[T](memo, key); ok {
			return found, id, nil
		}
	}
	t, err := driver.FindByID(r.Context(), id, relationships...)
	if err != nil || t == nil {
		return nil, id, &RecordLookupError{Param: recordParam, Err: err}
	}
	if memo != nil {
		storeMemoRecord(memo, key, t)
	}
	return t, id, nil
}
