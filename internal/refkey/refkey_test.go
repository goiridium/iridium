package refkey_test

import (
	"reflect"
	"testing"

	"github.com/goiridium/iridium/internal/refkey"
)

type city struct {
	Name string `form:"city_name"`
}

type line struct {
	SKU string `form:"sku,omitempty"`
	At  *city  `form:"at"`
}

type base struct {
	Code string `form:"code"`
}

type order struct {
	base
	Plain  string
	Hidden string `form:"-"`
	City   *city  `form:"city"`
	Lines  []*line
	Tagged []line `form:"tagged_lines"`
}

func TestFormPathSpellsAPathByItsFieldsFormTags(t *testing.T) {
	for path, want := range map[string]string{
		"Plain":              "Plain",
		"Code":               "code",
		"Hidden":             "Hidden",
		"City":               "city",
		"City.Name":          "city.city_name",
		"Lines[2].SKU":       "Lines[2].sku",
		"Tagged[0].At.Name":  "tagged_lines[0].at.city_name",
		"Missing.Name":       "Missing.Name",
		"Plain[0].Something": "Plain[0].Something",
	} {
		if got := refkey.FormPath(reflect.TypeFor[order](), path); got != want {
			t.Errorf("FormPath(%s) = %q, want %q", path, got, want)
		}
	}
	if got := refkey.FormPath(nil, "../City"); got != "../City" {
		t.Errorf("a form path became %q", got)
	}
}
