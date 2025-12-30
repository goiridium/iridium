package form

import (
	"net/url"
	"strings"

	"github.com/go-playground/form"
	"github.com/iridiumgo/iridium/core"
)

var encoder *form.Encoder
var decoder *form.Decoder

func init() {
	decoder = form.NewDecoder()

	//decoder.RegisterCustomTypeFunc(func(vals []string) (interface{}, error) {
	//	if len(vals) == 0 {
	//		return time.Time{}, nil
	//	}
	//
	//	if vals[0] == "" {
	//		return time.Time{}, nil
	//	}
	//	if strings.Contains(vals[0], ":") {
	//		return time.Parse("2006-01-02 15:04:05", vals[0])
	//	}
	//	return time.Parse("2006-01-02", vals[0])
	//}, time.Time{})

	encoder = form.NewEncoder()
}

func ParseFormToGorilla(values url.Values) url.Values {
	parsed := url.Values{}
	for k, v := range values {
		if len(v) == 0 {
			continue
		}
		parts := strings.Split(k, "+")
		last := parts[len(parts)-1]
		parsed[last] = v
	}
	return parsed
}

func FormValuesToType[T core.Model](values url.Values) (*T, error) {
	var typ T
	err := decoder.Decode(&typ, values)
	return &typ, err
}

func ParseTypeToValues[T core.Model](typ *T) (url.Values, error) {
	return encoder.Encode(typ)
}
