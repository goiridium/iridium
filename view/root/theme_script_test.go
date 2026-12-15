package root_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/view/root"
)

// The shell rendered every page dark (class="dark" on <html>) until the
// script bundle ran and switched to light unless the user had chosen dark, so
// most pages flashed dark and a system set to dark mode was never followed.
// The page has no theme class of its own; a script at the top of the head
// sets it before the page paints, from the user's choice or else the system's.
func TestThePageSetsItsThemeBeforeItPaints(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	viewdefaults.RegisterDefaultViews()

	ctx := context.WithValue(context.Background(), ctxkeys.NonceKey, "page-nonce")
	var out bytes.Buffer
	if err := root.Root().Render(templ.WithChildren(ctx, templ.NopComponent), &out); err != nil {
		t.Fatalf("render: %v", err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(out.String()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if class, has := doc.Find("html").Attr("class"); has {
		t.Errorf("<html> has class %q; the theme script sets it", class)
	}

	var theme *goquery.Selection
	doc.Find("head script").EachWithBreak(func(_ int, script *goquery.Selection) bool {
		if strings.Contains(script.Text(), "prefers-color-scheme") {
			theme = script
			return false
		}
		return true
	})
	if theme == nil {
		t.Fatalf("no theme script in the head: %s", out.String())
	}
	if nonce, _ := theme.Attr("nonce"); nonce != "page-nonce" {
		t.Errorf("theme script nonce %q, want the page's", nonce)
	}
	if _, external := theme.Attr("src"); external {
		t.Error("the theme script must run inline, before the page paints")
	}
	for _, want := range []string{`localStorage.getItem("theme")`, `classList.toggle("dark"`} {
		if !strings.Contains(theme.Text(), want) {
			t.Errorf("theme script lacks %s: %s", want, theme.Text())
		}
	}
	if stylesheet := doc.Find(`head link[rel="stylesheet"]`).First(); stylesheet.Length() == 1 {
		if theme.NextAllFiltered(`link[rel="stylesheet"]`).Length() == 0 {
			t.Error("the theme script must come before the stylesheets")
		}
	}
}
