package form

import (
	"net/url"
	"strings"
	"time"

	"github.com/go-playground/form"
)

var encoder *form.Encoder
var decoder *form.Decoder

func init() {
	decoder = form.NewDecoder()
	decoder.RegisterCustomTypeFunc(func(vals []string) (interface{}, error) {
		if len(vals) == 0 || vals[0] == "" {
			return time.Time{}, nil
		}
		return time.Parse("2006-01-02", vals[0])
	}, time.Time{})

	encoder = form.NewEncoder()
}

func ParseFormToGorilla(values url.Values) url.Values {
	parsed := url.Values{}
	for k, v := range values {
		parts := strings.Split(k, "+")
		last := parts[len(parts)-1]
		parsed[last] = v
	}
	return parsed
}

func FormValuesToType[T any](values url.Values) (*T, error) {
	var typ T
	err := decoder.Decode(&typ, values)
	return &typ, err
}
