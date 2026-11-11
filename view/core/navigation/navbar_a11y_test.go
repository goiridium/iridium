package navigation_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	coreNav "github.com/goiridium/iridium/core/layout/navigation"
	"github.com/goiridium/iridium/view/core/navigation"
)

func renderNav(t *testing.T, nav *coreNav.NavBar) *goquery.Document {
	t.Helper()
	viewdefaults.RegisterDefaultViews()
	var output bytes.Buffer
	ctx := context.WithValue(context.Background(), ctxkeys.PanelPath, "/admin")
	if err := navigation.NavBar(nav).Render(ctx, &output); err != nil {
		t.Fatalf("render: %v", err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(output.String()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return doc
}

func navLink(name, group string) *coreNav.NavLinkGroup {
	return &coreNav.NavLinkGroup{Group: group, Link: &coreNav.NavLink{Name: name, URL: "/" + name, Navigable: true}}
}

// Every sidebar group named the same heading id, so every group after the
// first was announced with the first group's name; a group without a
// heading named an id that didn't exist.
func TestSidebarGroupsAreNamedByTheirOwnHeading(t *testing.T) {
	nav := &coreNav.NavBar{
		NavTopMenu: coreNav.NavTopMenu{HiddenBool: true},
		Links:      []*coreNav.NavLinkGroup{navLink("home", ""), navLink("cities", "Places"), navLink("users", "People")},
	}
	doc := renderNav(t, nav)

	var names []string
	doc.Find("[data-sidebar-section] [role=group]").Each(func(_ int, group *goquery.Selection) {
		ref, ok := group.Attr("aria-labelledby")
		if !ok {
			if group.Find("h3").Length() != 0 {
				t.Error("a group with a heading has no aria-labelledby")
			}
			names = append(names, "")
			return
		}
		heading := doc.Find("#" + ref)
		if heading.Length() != 1 {
			t.Errorf("aria-labelledby %q matches %d elements", ref, heading.Length())
		}
		names = append(names, heading.Text())
	})
	if strings.Join(names, "|") != "|Places|People" {
		t.Errorf("groups are named %q, want \"\", Places and People", names)
	}
}

// The top link (the panel's home) always said it was the current page.
func TestTheTopLinkIsNotMarkedAsTheCurrentPage(t *testing.T) {
	nav := &coreNav.NavBar{NavTopMenu: coreNav.NavTopMenu{TitleStr: "Admin", LinkStr: "/admin"}}
	doc := renderNav(t, nav)
	top := doc.Find("a.ir-nav-top-link")
	if top.Length() != 1 {
		t.Fatalf("rendered %d top links", top.Length())
	}
	if value, ok := top.Attr("aria-current"); ok {
		t.Errorf("the top link has aria-current=%q", value)
	}
}
