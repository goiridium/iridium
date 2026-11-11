package form_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/components"
)

// A colour field saved any string: the browser's colour input only sends
// #rrggbb, but a crafted post stored "red" or markup for the app to use in a
// style. The field now refuses anything else.
func TestColorFieldRefusesValuesThatAreNotHexColours(t *testing.T) {
	schema := []field.IFormFieldResolvable[lengthLimitedModel]{components.NewColorResolvable[lengthLimitedModel, string]("Code")}
	for _, value := range []string{"red", "#fff", "#12345g", "#123456\n", "#1234567", "javascript:x", "url(x)"} {
		response, rows := saveLengthLimited(t, schema, lengthLimitedModel{Code: "#000000"}, url.Values{"Code": {value}}, []string{"Code"})
		if response.Code != http.StatusUnprocessableEntity || rows[0].Code != "#000000" {
			t.Errorf("saving %q: status %d, stored %q; want 422 and the stored colour kept", value, response.Code, rows[0].Code)
		}
	}
	for _, value := range []string{"#a1b2c3", "#A1B2C3"} {
		response, rows := saveLengthLimited(t, schema, lengthLimitedModel{Code: "#000000"}, url.Values{"Code": {value}}, []string{"Code"})
		if response.Code != http.StatusOK || rows[0].Code != value {
			t.Errorf("saving %q: status %d, stored %q; want it saved", value, response.Code, rows[0].Code)
		}
	}
}
