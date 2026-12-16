package navigation_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/layout/menu"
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

// The collapsed sidebar hides its labels, and its entries took their names
// from them: a screen reader announced each one as "link" or "button". The
// user button had no name in the top bar either.
func TestSidebarEntriesAreNamedWithoutTheirLabels(t *testing.T) {
	user := menu.MenuConcrete{Label: "Ada", Description: "ada@example.com"}
	entry := func(name string, external, navigable bool, children ...*coreNav.NavLinkGroup) *coreNav.NavLinkGroup {
		return &coreNav.NavLinkGroup{SubGroups: children, Link: &coreNav.NavLink{
			Name: name, URL: "/" + name, Visible: true, External: external, Navigable: navigable,
		}}
	}
	doc := renderNav(t, &coreNav.NavBar{
		NavTopMenu: coreNav.NavTopMenu{TitleStr: "Admin", DescriptionStr: "Operations"},
		Links: []*coreNav.NavLinkGroup{
			entry("home", false, true),
			entry("docs", true, true),
			entry("help", true, true, entry("child", false, true)),
			entry("places", false, true, entry("child", false, true)),
			entry("settings", false, false, entry("child", false, true)),
		},
		UserMenuObj: &user,
	})
	doc.Find("[data-sidebar-label], .ir-nav-top-content, .ir-menu-button-text, .ir-menu-button-avatar").Remove()

	entries := doc.Find("[data-sidebar-section] a, [data-sidebar-section] button[data-sidebar-link], .ir-nav-top-link, .ir-menu-button")
	named := map[string]bool{}
	entries.Each(func(_ int, entry *goquery.Selection) {
		name := entry.AttrOr("aria-label", "")
		if name == "" {
			html, _ := goquery.OuterHtml(entry)
			t.Errorf("an entry has no name: %s", html)
		}
		named[name] = true
	})
	for _, name := range []string{"Admin Operations", "home", "docs", "help", "places", "settings", "child", "Ada ada@example.com"} {
		if !named[name] {
			t.Errorf("no entry is named %q", name)
		}
	}
}

// The app's own name for the top link wins over its title.
func TestTheTopLinkKeepsItsOwnName(t *testing.T) {
	for _, isAction := range []bool{false, true} {
		doc := renderNav(t, &coreNav.NavBar{NavTopMenu: coreNav.NavTopMenu{
			TitleStr: "Admin", IsAction: isAction, Attributes: templ.Attributes{"aria-label": "Back to the website"},
		}})
		top := doc.Find(".ir-nav-top-link")
		if html, _ := goquery.OuterHtml(top); strings.Count(html, "aria-label=") != 1 || top.AttrOr("aria-label", "") != "Back to the website" {
			t.Errorf("the top link is %s", html)
		}
	}
}
