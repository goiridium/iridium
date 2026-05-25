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
		logger.Debug("id not found in query params yet was expected... Are you using a record action/page/etc.. for something that doesnt require it?")
		return nil, id, nil
	}
	if driver == nil {
		logger.Debug("Attempting to find model by id but driver is nil. You've likely failed to provide a driver for your action/page/form/etc... Your model is now nil")
		return nil, id, nil
	}
	t, err := driver.FindByID(id, relationships...)
	return t, id, err
}
