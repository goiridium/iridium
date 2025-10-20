package driver

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/logger"
)

func GetModelFromRequest[T any](r *http.Request, driver IDriver[T]) (*T, error) {
	id := r.PathValue("id")
	if id == "" {
		logger.Warn("id not found in query params")
		return nil, nil
	}
	return driver.FindByID(id)
}
