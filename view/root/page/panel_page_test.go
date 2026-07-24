package page

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	corepage "github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func TestWidgetsContainerClassKeepsSharedSpacingForGridLayouts(t *testing.T) {
	classes := strings.Fields(widgetsContainerClass(map[string]int{"lg": 2}))
	want := map[string]bool{
		"ir-panel-page-widgets":      false,
		"ir-panel-page-widgets-grid": false,
		"grid":                       false,
		"gap-4":                      false,
	}

	for _, class := range classes {
		if _, ok := want[class]; ok {
			want[class] = true
		}
	}

	for class, found := range want {
		if !found {
			t.Errorf("expected widget grid class %q in %q", class, classes)
		}
	}
}

func TestPanelPageRendersNativeCustomPageExtensions(t *testing.T) {
	instance := &panel.PanelPageInstance{
		PanelPageConcrete: &panel.PanelPageConcrete{
			TitleStr:            "Dashboard",
			AttributesObj:       templ.Attributes{"x-data": "dashboard", "data-page-controller": "true"},
			HeaderAttributesObj: templ.Attributes{"x-show": "headerVisible"},
			HeaderComponentsArr: []templ.Component{templ.Raw(`<div data-custom-header>Toolbar</div>`)},
		},
		BasePageInstance: &corepage.BasePageInstance{
			ContentObj: templ.Raw(`<div data-custom-content>Content</div>`),
		},
	}

	var out bytes.Buffer
	if err := NewPanelPage(instance).Component().Render(context.Background(), &out); err != nil {
		t.Fatalf("render panel page: %v", err)
	}
	html := out.String()
	for _, expected := range []string{
		`x-data="dashboard"`,
		`data-page-controller="true"`,
		`x-show="headerVisible"`,
		`data-custom-header`,
		`data-custom-content`,
	} {
		if !strings.Contains(html, expected) {
			t.Fatalf("expected %q in %s", expected, html)
		}
	}
	if strings.Index(html, `data-custom-header`) > strings.Index(html, `data-custom-content`) {
		t.Fatalf("header component should render before page content: %s", html)
	}
}
