package routeparam

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

// ParameterError reports a missing, malformed, or out-of-range route value.
// It intentionally contains no user data beyond the parameter name.
type ParameterError struct {
	Name string
	Err  error
}

func (e *ParameterError) Error() string {
	return fmt.Sprintf("invalid route parameter %q: %v", e.Name, e.Err)
}

func (e *ParameterError) Unwrap() error { return e.Err }

// HTTPStatus treats malformed relationship scopes as unavailable resources.
func (e *ParameterError) HTTPStatus() int { return http.StatusNotFound }

// Int reads and validates an integer route parameter from a request.
func Int(r *http.Request, name string, minValue, maxValue int) (int, error) {
	if r == nil {
		return 0, &ParameterError{Name: name, Err: errors.New("request is nil")}
	}
	return IntValue(name, r.PathValue(name), minValue, maxValue)
}

// IntValue validates a route value supplied by a framework context.
func IntValue(name, raw string, minValue, maxValue int) (int, error) {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, &ParameterError{Name: name, Err: errors.New("must be an integer")}
	}
	if value < minValue || value > maxValue {
		return 0, &ParameterError{Name: name, Err: fmt.Errorf("must be between %d and %d", minValue, maxValue)}
	}
	return value, nil
}
