package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A literal given to a setter that changed gets an error result and nil
// returns; one on another context, and nested literals, keep theirs; what
// needs a hand fix is listed.
func TestItRewritesTheCallbacksOfTheSettersThatChanged(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "forms.go")
	if err := os.WriteFile(path, []byte(fixtureInput), 0o644); err != nil {
		t.Fatal(err)
	}
	tl := newTool()
	if err := tl.load(dir); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := tl.run(false, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != fixtureWant {
		t.Errorf("rewritten:\n%s\nwant:\n%s", got, fixtureWant)
	}
	for _, want := range []string{
		"forms.go:46:17: PlaceholderFn is given label, declared without an error result",
		"forms.go:31:57: NotInFn callback returns its 2 values from one call",
		"forms.go:60:19: LabelFn takes a callback on *ctxform.Field without an error result",
		"rewrote 8 callbacks in 1 files; 3 places to fix by hand",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}

	// A second run finds nothing left to rewrite.
	again := newTool()
	if err := again.load(dir); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	again.run(true, &out, &errOut)
	if !strings.Contains(out.String(), "would rewrite 0 callbacks") {
		t.Errorf("a second run would rewrite more:\n%s", out.String())
	}
}

// A table's callbacks are told apart by their contexts too: a column's
// LabelFn and a cell's StateFnAs, through the alias command's
// TableCellContext and called with its type argument, changed; a HiddenFn on
// the table's own context is no setter that did.
func TestItRewritesTableCallbacksByTheirContexts(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "table.go")
	if err := os.WriteFile(path, []byte(tableInput), 0o644); err != nil {
		t.Fatal(err)
	}
	tl := newTool()
	if err := tl.load(dir); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := tl.run(false, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != tableWant {
		t.Errorf("rewritten:\n%s\nwant:\n%s", got, tableWant)
	}
	if !strings.Contains(out.String(), "rewrote 2 callbacks in 1 files; 0 places to fix by hand") {
		t.Errorf("output:\n%s", out.String())
	}
}

// An action's, button's and menu's callbacks changed on every context they
// are built on: a header action's, the user menu's, a table's click and bulk
// actions'. A HiddenFn on a table's own context still is no setter that did.
func TestItRewritesActionCallbacksOnEveryContext(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "actions.go")
	if err := os.WriteFile(path, []byte(actionInput), 0o644); err != nil {
		t.Fatal(err)
	}
	tl := newTool()
	if err := tl.load(dir); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := tl.run(false, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != actionWant {
		t.Errorf("rewritten:\n%s\nwant:\n%s", got, actionWant)
	}
	if !strings.Contains(out.String(), "rewrote 4 callbacks in 1 files; 0 places to fix by hand") {
		t.Errorf("output:\n%s", out.String())
	}
}

const actionInput = `package app

import (
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxtable"
)

func actions() {
	export.HiddenFn(func(ctx *ctxaction.Action) bool { return false })
	panel.NewUserMenu().LabelFn(func(ctx *ctxpanel.PanelMenu) string { return "Ada" })
	table.New[Order](nil).
		ClickHiddenFn(func(ctx *ctxtable.TableRowAction[Order]) bool { return false }).
		HiddenFn(func(ctx *ctxdriver.Table) bool { return false })
	archive.DisabledFn(func(*ctxtable.Table[Order]) bool { return true })
}
`

const actionWant = `package app

import (
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxtable"
)

func actions() {
	export.HiddenFn(func(ctx *ctxaction.Action) (bool, error) { return false, nil })
	panel.NewUserMenu().LabelFn(func(ctx *ctxpanel.PanelMenu) (string, error) { return "Ada", nil })
	table.New[Order](nil).
		ClickHiddenFn(func(ctx *ctxtable.TableRowAction[Order]) (bool, error) { return false, nil }).
		HiddenFn(func(ctx *ctxdriver.Table) bool { return false })
	archive.DisabledFn(func(*ctxtable.Table[Order]) (bool, error) { return true, nil })
}
`

const tableInput = `package app

import (
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column/columns"
)

func table() {
	columns.NewText[Order]("Total").
		LabelFn(func(ctx *ctxdriver.Column) string { return "Total" }).
		StateFnAs[int](func(total int, ctx TableCellContext) string { return "" }).
		HiddenFn(func(ctx *ctxdriver.Table) bool { return false })
}
`

const tableWant = `package app

import (
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column/columns"
)

func table() {
	columns.NewText[Order]("Total").
		LabelFn(func(ctx *ctxdriver.Column) (string, error) { return "Total", nil }).
		StateFnAs[int](func(total int, ctx TableCellContext) (string, error) { return "", nil }).
		HiddenFn(func(ctx *ctxdriver.Table) bool { return false })
}
`

const fixtureInput = `package app

import (
	"strconv"

	"example.com/app/aliaspkg"
	"github.com/goiridium/iridium/core/context/ctxbase"
	cf "github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
)

type Order struct{ Total int }

type OrderCtx = *cf.Field[Order]

func label(ctx *cf.Field[Order]) string { return "Total" }

func form() {
	// A plain label.
	fields.NewInput[Order]("Total").
		LabelFn(func(ctx *cf.Field[Order]) string {
			if ctx == nil {
				return "none" // no context
			}
			return "Total"
		}).
		HiddenFn(func(ctx OrderCtx) bool { return false }).
		InFn(func(ctx *cf.Field[Order]) (allowed []string, run bool) {
			return []string{"a"}, true
		}).
		NotInFn(func(ctx *cf.Field[Order]) ([]string, bool) { return disallowed(ctx) }).
		LengthBetweenFn(func(ctx *cf.Field[Order]) (min, max int, run bool) {
			min, max = 1, 2
			run = true
			return
		}).
		FormatFn(func(value string, ctx aliaspkg.FieldContext) string {
			n, err := strconv.Atoi(value)
			if err != nil {
				return value
			}
			inner := func() string { return "nested" }
			_ = inner
			return strconv.Itoa(n * 2)
		}).
		PlaceholderFn(label).
		DescriptionFn(func(ctx *cf.Field[Order]) (string, error) { return "done", nil })
	form.New[Order](nil).
		SubmitLabelFn(func(ctx *cf.FormSubmit[Order]) string { return "Save" }).
		IDFn(func(ctx *ctxbase.Context) string { return "orders" })
	fields.NewInput[Order]("Code").
		Rules(rules.InFn(func(ctx ctxrules.ICtxRule) ([]string, bool) { return nil, false }))
}

func disallowed(ctx *cf.Field[Order]) ([]string, bool) { return nil, false }

type myField struct{}

// LabelFn wraps the field's.
func (m *myField) LabelFn(fn func(ctx *cf.Field[Order]) string) *myField { return m }
`

const fixtureWant = `package app

import (
	"strconv"

	"example.com/app/aliaspkg"
	"github.com/goiridium/iridium/core/context/ctxbase"
	cf "github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
)

type Order struct{ Total int }

type OrderCtx = *cf.Field[Order]

func label(ctx *cf.Field[Order]) string { return "Total" }

func form() {
	// A plain label.
	fields.NewInput[Order]("Total").
		LabelFn(func(ctx *cf.Field[Order]) (string, error) {
			if ctx == nil {
				return "none", nil // no context
			}
			return "Total", nil
		}).
		HiddenFn(func(ctx OrderCtx) (bool, error) { return false, nil }).
		InFn(func(ctx *cf.Field[Order]) (allowed []string, run bool, _ error) {
			return []string{"a"}, true, nil
		}).
		NotInFn(func(ctx *cf.Field[Order]) ([]string, bool, error) { return disallowed(ctx) }).
		LengthBetweenFn(func(ctx *cf.Field[Order]) (min, max int, run bool, _ error) {
			min, max = 1, 2
			run = true
			return
		}).
		FormatFn(func(value string, ctx aliaspkg.FieldContext) (string, error) {
			n, err := strconv.Atoi(value)
			if err != nil {
				return value, nil
			}
			inner := func() string { return "nested" }
			_ = inner
			return strconv.Itoa(n * 2), nil
		}).
		PlaceholderFn(label).
		DescriptionFn(func(ctx *cf.Field[Order]) (string, error) { return "done", nil })
	form.New[Order](nil).
		SubmitLabelFn(func(ctx *cf.FormSubmit[Order]) (string, error) { return "Save", nil }).
		IDFn(func(ctx *ctxbase.Context) (string, error) { return "orders", nil })
	fields.NewInput[Order]("Code").
		Rules(rules.InFn(func(ctx ctxrules.ICtxRule) ([]string, bool) { return nil, false }))
}

func disallowed(ctx *cf.Field[Order]) ([]string, bool) { return nil, false }

type myField struct{}

// LabelFn wraps the field's.
func (m *myField) LabelFn(fn func(ctx *cf.Field[Order]) string) *myField { return m }
`

// Authorize's checks gained an error after their auth.Response, on pages,
// record pages and actions; auth.AllowWhen's check has it already.
func TestItRewritesAuthorizeChecks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "access.go")
	if err := os.WriteFile(path, []byte(authorizeInput), 0o644); err != nil {
		t.Fatal(err)
	}
	tl := newTool()
	if err := tl.load(dir); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := tl.run(false, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != authorizeWant {
		t.Errorf("rewritten:\n%s\nwant:\n%s", got, authorizeWant)
	}
	if !strings.Contains(out.String(), "rewrote 3 callbacks in 1 files; 0 places to fix by hand") {
		t.Errorf("output:\n%s", out.String())
	}
}

const authorizeInput = `package app

import (
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxpanel"
)

func access() {
	page.Authorize(func(ctx *ctxpanel.PanelPage) auth.Response { return auth.Deny("") })
	record.Authorize(func(ctx *ctxpanel.PanelPageRecord[Order]) auth.Response {
		if ctx.Model == nil {
			return auth.DenyAsNotFound()
		}
		return auth.Allow()
	})
	export.Authorize(func(*ctxaction.Action) auth.Response { return auth.Allow() })
	group.Authorize(auth.AllowWhen(func(*ctxpanel.PanelPage) bool { return true }))
}
`

const authorizeWant = `package app

import (
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxpanel"
)

func access() {
	page.Authorize(func(ctx *ctxpanel.PanelPage) (auth.Response, error) { return auth.Deny(""), nil })
	record.Authorize(func(ctx *ctxpanel.PanelPageRecord[Order]) (auth.Response, error) {
		if ctx.Model == nil {
			return auth.DenyAsNotFound(), nil
		}
		return auth.Allow(), nil
	})
	export.Authorize(func(*ctxaction.Action) (auth.Response, error) { return auth.Allow(), nil })
	group.Authorize(auth.AllowWhen(func(*ctxpanel.PanelPage) bool { return true }))
}
`
