package page

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views/defaults/hooks"
	corepage "github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/internal/registry"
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
	instance := &pages.PanelPageInstance{
		PanelPageConcrete: &pages.PanelPageConcrete{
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

type headerWidgetStub struct{}

func (headerWidgetStub) GetSlug() string               { return "stats" }
func (headerWidgetStub) GetColumnSpan() map[string]int { return nil }
func (headerWidgetStub) SetColumnSpan(map[string]int)  {}
func (headerWidgetStub) Component() templ.Component    { return templ.Raw(`<div data-stub-widget></div>`) }

// The stylesheet spaces page content below header widgets only when the
// header container holds a widget, so an empty container adds no gap.
func TestPanelPageMarksHeaderWidgetContainerOnlyWhenItHasWidgets(t *testing.T) {
	render := func(widgets ...widget.IWidgetConcrete) string {
		instance := &pages.PanelPageInstance{
			PanelPageConcrete: &pages.PanelPageConcrete{TitleStr: "Products", HeaderWidgetsArr: widgets},
			BasePageInstance:  &corepage.BasePageInstance{ContentObj: templ.Raw(`<div data-table></div>`)},
		}
		var out bytes.Buffer
		if err := NewPanelPage(instance).Component().Render(context.Background(), &out); err != nil {
			t.Fatalf("render panel page: %v", err)
		}
		return out.String()
	}

	with := render(headerWidgetStub{})
	if !strings.Contains(with, `class="ir-panel-page-widgets" data-has-widgets>`) {
		t.Fatalf("header widget container should be marked when it has widgets: %s", with)
	}
	if strings.Count(with, "data-has-widgets") != 1 {
		t.Fatalf("only the header container should be marked: %s", with)
	}
	if without := render(); strings.Contains(without, "data-has-widgets") {
		t.Fatalf("an empty header container should not be marked: %s", without)
	}
}

// The content hooks rendered in the shell, inside #content, which a sidebar
// navigation replaces with the page alone: ContentTop and ContentBottom
// showed on a full load and vanished on the next navigation. They come with
// the page now.
func TestPanelPageRendersTheContentHooks(t *testing.T) {
	registry.RegisterStaticView(hooks.ContentTop, templ.Raw(`<div data-content-top-hook></div>`))
	registry.RegisterStaticView(hooks.ContentBottom, templ.Raw(`<div data-content-bottom-hook></div>`))
	t.Cleanup(func() {
		registry.RegisterStaticView(hooks.ContentTop, templ.NopComponent)
		registry.RegisterStaticView(hooks.ContentBottom, templ.NopComponent)
	})
	instance := &pages.PanelPageInstance{
		PanelPageConcrete: &pages.PanelPageConcrete{TitleStr: "Orders"},
		BasePageInstance:  &corepage.BasePageInstance{ContentObj: templ.Raw(`<div data-page-content></div>`)},
	}

	var out bytes.Buffer
	if err := NewPanelPage(instance).Component().Render(context.Background(), &out); err != nil {
		t.Fatalf("render panel page: %v", err)
	}
	html := out.String()
	top, content, bottom := strings.Index(html, "data-content-top-hook"), strings.Index(html, "data-page-content"), strings.Index(html, "data-content-bottom-hook")
	if top < 0 || bottom < 0 || !(top < content && content < bottom) {
		t.Fatalf("want the top hook, the page, then the bottom hook: %s", html)
	}
}
