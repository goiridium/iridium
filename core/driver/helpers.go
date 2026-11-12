package driver

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/logger"
)

// RecordLookupError reports that a route-selected record is unavailable. The
// record value is deliberately omitted from the public error.
type RecordLookupError struct {
	Param string
	Err   error
}

func (e *RecordLookupError) Error() string {
	return fmt.Sprintf("record for route parameter %q is unavailable", e.Param)
}

func (e *RecordLookupError) Unwrap() error { return e.Err }

func (e *RecordLookupError) HTTPStatus() int { return http.StatusNotFound }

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
