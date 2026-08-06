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

func TestPanelPageRendersBreadcrumbs(t *testing.T) {
	instance := &panel.PanelPageInstance{
		PanelPageConcrete: &panel.PanelPageConcrete{
			TitleStr: "View Appointment",
			BreadcrumbsArr: []panel.Breadcrumb{
				{Name: "Admin", URL: "/admin"},
				{Name: "Appointments", URL: "/admin/appointments"},
				{Name: "View Appointment"},
			},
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
		`class="ir-breadcrumbs"`,
		`aria-label="Breadcrumb"`,
		`href="/admin"`,
		`href="/admin/appointments"`,
		`class="ir-breadcrumbs-current"`,
		`aria-current="page"`,
		`>View Appointment<`,
	} {
		if !strings.Contains(html, expected) {
			t.Fatalf("expected %q in %s", expected, html)
		}
	}

	// The current page must render as plain text, not a link.
	if strings.Contains(html, `href="/admin/appointments"`) == false {
		t.Fatalf("expected linked crumbs in %s", html)
	}
	linkCount := strings.Count(html, `class="ir-breadcrumbs-link"`)
	if linkCount != 2 {
		t.Fatalf("expected 2 linked crumbs, got %d in %s", linkCount, html)
	}
}

func TestPanelPageOmitsBreadcrumbsWhenNoneResolved(t *testing.T) {
	instance := &panel.PanelPageInstance{
		PanelPageConcrete: &panel.PanelPageConcrete{TitleStr: "Dashboard"},
		BasePageInstance: &corepage.BasePageInstance{
			ContentObj: templ.Raw(`<div data-custom-content>Content</div>`),
		},
	}

	var out bytes.Buffer
	if err := NewPanelPage(instance).Component().Render(context.Background(), &out); err != nil {
		t.Fatalf("render panel page: %v", err)
	}
	if strings.Contains(out.String(), `ir-breadcrumbs`) {
		t.Fatalf("expected no breadcrumbs markup, got %s", out.String())
	}
}
