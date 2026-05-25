package driver

import (
	"net/http"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/logger"
)

// TODO - there could be usages of there where we are not providing relationships and need to...
// Or need to instruct users to do a preload/join manually.
func GetModelFromRequest[T core.Model](r *http.Request, driver IDriver[T], relationships ...string) (*T, string, error) {
	id := r.PathValue("id")
	if id == "" {
		logger.Warn("id not found in query params")
		return nil, id, nil
	}
	if driver == nil {
		logger.Warn("Attempting to find model by id but driver is nil")
		return nil, id, nil
	}
	t, err := driver.FindByID(id, relationships...)
	return t, id, err
}
