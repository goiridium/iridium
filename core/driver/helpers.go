package driver

import (
	"errors"
	"net/http"
)

func GetModelFromRequest[T any](r *http.Request, driver IDriver[T]) (*T, error) {
	id := r.PathValue("id")
	if id == "" {
		return nil, errors.New("id not found in query params")
	}
	return driver.FindByID(id)
}
