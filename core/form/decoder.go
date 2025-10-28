package form

import (
	"log"
	"net/url"
	"strings"

	"github.com/go-playground/form"
)

/*
So the name and id need to be the form paths
Take the form paths & remove any +'s. So that way we can have Name.Whatever
or Name[2].Whatever so we can have relationships.
*/
var encoder *form.Encoder
var decoder *form.Decoder

func ParseFormToGorilla(values url.Values) url.Values {
	parsed := url.Values{}

	for k, v := range values {
		// Split by +
		parts := strings.Split(k, "+")
		// Take only the last part
		last := parts[len(parts)-1]

		parsed[last] = v
	}

	return parsed
}

func FormValuesToType[T any](values url.Values) (*T, error) {
	decoder = form.NewDecoder()
	var typ T

	// must pass a pointer
	err := decoder.Decode(&typ, values)
	if err != nil {
		log.Panic(err)
	}
	return &typ, nil
}

func ParseTypeToValues[T any](typ *T) url.Values {
	values, err := encoder.Encode(typ)
	if err != nil {
		log.Panic(err)
	}
	return values
}
