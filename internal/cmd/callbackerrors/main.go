// Command callbackerrors updates code for the builder setters whose
// callbacks return an error (a field's LabelFn, HiddenFn, InFn; see
// MIGRATING.md). A func literal given straight to one of them gets error as
// its last result, and its return statements return nil for it:
//
//	LabelFn(func(ctx *ctxform.Field[Order]) string { return "Total" })
//	LabelFn(func(ctx *ctxform.Field[Order]) (string, error) { return "Total", nil })
//
// So do the access checks given to Authorize, whose auth.Response gains an
// error after it.
//
// Run it from an Iridium checkout on an app's directories:
//
//	go run ./internal/cmd/callbackerrors [-n] DIR...
//
// It reads the Go files of each directory and its subdirectories (skipping
// vendor, testdata, node_modules, hidden directories and templ's generated
// _templ.go files) without building them, so it needs no module setup and
// runs on code that doesn't compile. A literal is rewritten only when one of
// its parameters is the context of a setter of that name that changed
// (*ctxform.Field[M], *ctxdriver.Column, ...), as written or through an
// alias (an alias package's FieldContext or TableCellContext, a type alias
// of the app's): a rule constructor's callback (rules.InFn's, which takes a
// ctxrules.ICtxRule), which hasn't changed, is left as it is. With -n it
// reports what it would change and writes nothing.
//
// It lists what it leaves for a hand fix, each with its position:
//   - a setter given a callback other than a func literal: a named function,
//     a method value, a variable, or a callback built by another call;
//   - a return statement that gives a callback's values from one call
//     (return allowed(ctx) in an InFn callback): the call has no error to
//     return;
//   - a method of the app's own named like one of the setters whose callback
//     takes their context with no error result: a wrapper, whose callers
//     need it to take the new shape.
//
// Returns in a func literal nested in a callback are that literal's own and
// are left alone. Named results gain "_ error", so a naked return still
// returns a nil error. The files it writes are gofmt-formatted.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// kind is a context a setter's callback takes.
type kind int

const (
	fieldContext        kind = iota + 1 // *ctxform.Field[M]
	formContext                         // *ctxform.FormSubmit[M]
	bareContext                         // *ctxbase.Context
	tableContext                        // *ctxdriver.Table
	columnContext                       // *ctxdriver.Column
	cellContext                         // *ctxdriver.TableCell[M]
	rowContext                          // *ctxdriver.TableRow[M]
	rowActionContext                    // *ctxtable.TableRowAction[M]
	pageContext                         // *ctxpanel.PanelPage
	recordPageContext                   // *ctxpanel.PanelPageRecord[M]
	widgetContext                       // *ctxwidget.Widget
	actionContext                       // *ctxaction.Action
	recordActionContext                 // *ctxaction.RecordActionContext[M]
	tableActionContext                  // *ctxtable.Table[M]
	menuContext                         // *ctxpanel.PanelMenu
	notificationContext                 // *ctxnotification.Action[P]
)

func (k kind) String() string {
	switch k {
	case fieldContext:
		return "*ctxform.Field"
	case formContext:
		return "*ctxform.FormSubmit"
	case bareContext:
		return "*ctxbase.Context"
	case tableContext:
		return "*ctxdriver.Table"
	case columnContext:
		return "*ctxdriver.Column"
	case cellContext:
		return "*ctxdriver.TableCell"
	case rowContext:
		return "*ctxdriver.TableRow"
	case rowActionContext:
		return "*ctxtable.TableRowAction"
	case pageContext:
		return "*ctxpanel.PanelPage"
	case recordPageContext:
		return "*ctxpanel.PanelPageRecord"
	case widgetContext:
		return "*ctxwidget.Widget"
	case actionContext:
		return "*ctxaction.Action"
	case recordActionContext:
		return "*ctxaction.RecordActionContext"
	case tableActionContext:
		return "*ctxtable.Table"
	case menuContext:
		return "*ctxpanel.PanelMenu"
	case notificationContext:
		return "*ctxnotification.Action"
	}
	return "?"
}

// setters are the builder methods whose callback gained an error result,
// by the context their callback takes. They are the methods that change
// changed, taken from its diff; no other builder method of the same name
// takes a callback on the same context, so a literal's context tells them
// apart from the setters that didn't change.
var setters = map[kind][]string{
	// The form fields', display fields', layouts' and their rules' setters.
	fieldContext: {
		"AcceptFn", "AcceptedFn", "AddLabelFn", "AllowInputFn",
		"AllowedExtensionsFn", "AllowedMIMETypesFn", "AlphaDashFn", "AlphaFn",
		"AlphaNumericFn", "AltFn", "ArrayContainsFn", "ArrayCountBetweenFn",
		"ArrayCountFn", "ArrayDistinctFn", "ArrayDoesntContainFn",
		"ArrayMaxCountFn", "ArrayMinCountFn", "AsciiFn", "AsideFn", "AttributesFn",
		"AutocompleteFn", "BackLabelFn", "BlockedExtensionsFn", "BooleanFn",
		"BroadcastFn", "CaptureFn", "CaptureModeFn", "CheckboxFn", "ClearableFn",
		"CollapseDurationFn", "CollapseMinPxFn", "CollapsibleFn", "ColorFn",
		"ColumnSpanFixedFn", "ColumnSpanFn", "ColumnSpanFullFn", "ComponentFn",
		"CopyableFn", "CustomConfigFn", "DateAfterFn", "DateAfterOrEqualFn",
		"DateBeforeFn", "DateBeforeOrEqualFn", "DateEqualsFn", "DebounceFn",
		"DecimalsFn", "DeclinedFn", "DefaultHourFn", "DefaultMinuteFn",
		"DefaultTabFn", "DefaultValueFn", "DehydratedFn", "DeletableFn",
		"DescriptionFn", "DescriptionsFn", "DigitsFn", "DisabledFn",
		"DisabledOptionsFn", "DisplayFormatFn", "DoNotRetainStateFn",
		"DoesntEndWithFn", "DoesntStartWithFn", "DraggableFn", "DuplicableFn",
		"EmailFn", "EndsWithFn", "EqualsFn", "EqualsIntegerFn", "ExactLengthFn",
		"FieldHiddenFn", "FormatFn", "GreaterThanFn", "GreaterThanOrEqualFn",
		"GroupedFn", "HeaderPositionFn", "HiddenFn", "HideBorderFn",
		"HideCalendarFn", "HideRequiredFn", "HourIncrementFn", "IPAddressFn",
		"IPAddressWithPortFn", "IconFn", "InFn", "InlineFn", "IntegerFn", "IsFn",
		"JSONFn", "KeyLabelFn", "KeyPlaceholderFn", "LabelFn", "LengthBetweenFn",
		"LengthFn", "LessThanFn", "LessThanOrEqualFn", "LiveFn", "LiveOnBlurFn",
		"LocationFn", "LowercaseFn", "MaxDateFn", "MaxFilenameLengthFn", "MaxFn",
		"MaxLengthFn", "MaxParallelUploadsFn", "MaxSizeBytesFn", "MaxValueFn",
		"MinDateFn", "MinFn", "MinLengthFn", "MinValueFn", "MinuteIncrementFn",
		"ModeFn", "MoneyFn", "MultipleFn", "NativeMobileFn", "NextLabelFn",
		"NoCaptureFn", "NoHeaderFn", "NoResultsFn", "NotInFn", "NotRegexFn",
		"NullableFn", "NumberBetweenFn", "NumericFn", "NumericStepFn", "OptionsFn",
		"OptionsUnorderedFn", "PathFn", "PatternFn", "PlaceholderFn",
		"PostfixIconFn", "PostfixTextFn", "PrefixIconFn", "PrefixTextFn",
		"ProhibitedFn", "ProhibitsFn", "ReadOnlyFn", "RegexFn",
		"RemoteSearchDebounceFn", "ReorderableFn", "RequiredFn", "ResizableFn",
		"RowsFn", "RulesFn", "SameFn", "SchemaColumnsFixedFn", "SchemaColumnsFn",
		"ScrollableFn", "SearchableFn", "ShortcutFn", "ShowSecondsFn",
		"ShowTimeFn", "SingleFn", "SingleLineFn", "SkippableFn", "SpellCheckFn",
		"StartCollapsedFn", "StartsWithFn", "StateArrFn", "StateFn", "StepFn",
		"StorageMaxDirSizeFn", "StorageMaxFileCountFn", "SubmitLabelFn",
		"TempMaxDirSizeFn", "TempMaxFileCountFn", "Time24HrFn", "TitleFn",
		"ToneFn", "TooltipFn", "TypeFn", "URLFn", "UppercaseFn",
		"ValidationMessagesFn", "ValueLabelFn", "ValuePlaceholderFn", "VariantFn",
		"VisibleFn", "VisualPasswordFn", "WeekNumbersFn", "WhitelistDatesFn",
	},
	// The form's own setters, and the repeaters' counts.
	formContext: {
		"CardFn", "ConfirmationMessageFn", "ConfirmationTitleFn", "DisabledFn",
		"FixedCountFn", "HideFooterFn", "MaxCountFn", "MinCountFn",
		"RequiresConfirmationFn", "SchemaColumnsFixedFn", "SchemaColumnsFn",
		"SubmitButtonFn", "SubmitLabelFn", "SubmitTooltipFn",
	},
	// The form's and table's IDFn, the form's OperationFn, and the
	// panel's own setters.
	bareContext: {
		"IDFn", "OperationFn", "RevealTopBarFn", "SetFEIDFn", "SidebarStyleFn",
	},
	// The table's own setters.
	tableContext: {
		"ActiveFilterPositionFn", "ActiveSortingLabelsFn", "AttributesFn",
		"BulkActionPositionFn", "ClickToSelectFn", "DensityFn",
		"DragSelectRowsFn", "EmptyMessageFn", "GroupedActionPositionFn",
		"InfiniteRowAttributesFn", "InfiniteScrollFn",
		"InfiniteScrollingBottomBarFn", "LiveFn", "LivePulseFn", "MultiSortFn",
		"PaginationStyleFn", "PerPageFn", "PersistFn", "PollFn",
		"PollIntervalFn", "ReorderableFn", "RightClickContextMenuFn",
		"SearchDebounceFn", "TitleDescriptionFn", "TitleFn", "TitleIconFn",
	},
	// The columns' and filters' setters.
	columnContext: {
		"AttributesFn", "CheckboxFn", "DefaultValueArrFn", "DefaultValueFn",
		"DescriptionFn", "DisabledFn", "DisabledOptionsFn", "ExcludeFn",
		"HiddenFn", "IncludeFn", "LabelFn", "MaxDateFn", "MinDateFn",
		"MultipleFn", "NoResultsFn", "NullableFn", "OptionsFn", "PlaceholderFn",
		"PostfixIconFn", "PrefixIconFn", "SearchableFn", "SingleLineFn",
		"SortableFn", "TabsAttributesFn", "TabsFn", "TabsShortcutsFn",
		"TooltipFn", "ViewHookFn", "WhitelistDatesFn",
	},
	// The columns' setters for each cell.
	cellContext: {
		"AltPathFn", "CellAttributesFn", "CellTooltipFn",
		"ComponentAttributesFn", "ComponentFn", "CustomColorFn", "IconFn",
		"PathFn", "PostfixIconFn", "PrefixIconFn", "RoundedFn", "StateFn",
		"StateFnAs", "VariantFn",
	},
	rowContext: {
		"ClickURLFn",
	},
	// A table's row setters, its row actions' groups and its click
	// actions'; their actions' own are actionSetters.
	rowActionContext: {
		"ClickHiddenFn", "ClickModalDescriptionFn", "ClickModalSubmitLabelFn",
		"ClickModalTitleFn", "DoubleClickHiddenFn",
		"DoubleClickModalDescriptionFn", "DoubleClickModalSubmitLabelFn",
		"DoubleClickModalTitleFn", "HideShortcutFn", "MenuTitleFn",
		"RowAttributesFn", "RowBackgroundColorFn", "ShortcutFn",
		"ShowGroupNamesFn", "TriggerDisabledFn", "TriggerIconFn",
		"TriggerLabelFn", "TriggerSizeFn", "TriggerStyleFn",
	},
	// The pages', navigation links' and resources' setters.
	pageContext: {
		"ContentSizeFn", "DescriptionFn", "NavGroupFn", "NavHiddenFn",
		"NavIconFn", "NavLabelFn", "NavOrderFn", "NavTooltipFn", "NavVisibleFn",
		"TabHiddenFn", "TabIconFn", "TabLabelFn", "TabOrderFn", "TabVisibleFn",
		"TitleFn", "VerticalPaddingFn",
	},
	// The widgets' and stats' setters.
	widgetContext: {
		"ChartDataFn", "ChartTypeFn", "DescriptionFn", "HiddenFn", "IconFn",
		"LabelFn", "TitleFn", "VisibleFn",
	},
	// A record page's own setters.
	recordPageContext: {
		"ContentSizeFn", "DescriptionFn", "TitleFn", "VerticalPaddingFn",
	},
}

// actionSetters are the setters of actions, menu actions, buttons and menus,
// which changed on every context Iridium builds them on: actionContexts.
//
// Authorize is among them: the access checks of pages, navigation groups,
// resources and actions, all on these contexts, return an error after their
// auth.Response.
var actionSetters = []string{
	"AttributesFn", "Authorize", "AvatarFn", "ConfirmationMessageFn",
	"ConfirmationTitleFn", "DescriptionFn", "DisabledFn", "GroupNameFn",
	"HTMLLinkFn", "HiddenFn", "HideShortcutFn", "IconFn", "LabelFn",
	"ModalDescriptionFn", "ModalSubmitLabelFn", "ModalTitleFn",
	"OffsetPxFn", "PositionFn", "RequiresConfirmationFn", "ShortcutFn",
	"ShowGroupNamesFn", "SizeFn", "StyleFn", "TitleFn", "TooltipFn",
	"URLFn",
}

// actionContexts are the contexts actions, buttons and menus are built on: a
// page's header actions, a record page's, a table's header, bulk and row
// actions, the user menu's, a notification's.
var actionContexts = []kind{
	actionContext, recordActionContext, pageContext, recordPageContext,
	tableActionContext, rowActionContext, menuContext, notificationContext,
}

// contextAliases are the aliases of a callback context that code generated
// by Iridium's alias command declares.
var contextAliases = map[string]ctxType{
	"FieldContext":     {kind: fieldContext, pointer: true},
	"TableCellContext": {kind: cellContext, pointer: true},
}

// ctxType is a type that is a callback context, or the context's struct
// type when pointer is false (ctxform.Field[M] rather than *ctxform.Field[M]).
type ctxType struct {
	kind    kind
	pointer bool
}

func main() {
	dryRun := flag.Bool("n", false, "report the changes without writing them")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: callbackerrors [-n] DIR...\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	t := newTool()
	for _, dir := range flag.Args() {
		if err := t.load(dir); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	os.Exit(t.run(*dryRun, os.Stdout, os.Stderr))
}

type file struct {
	path    string
	src     []byte
	ast     *ast.File
	imports map[string]string // local name -> import path
}

type tool struct {
	fset    *token.FileSet
	files   []*file
	byName  map[string]map[kind]bool
	aliases map[string]ctxType
	// clashes are alias names declared for different types: they match
	// nothing.
	clashes map[string]bool
	failed  bool
}

func newTool() *tool {
	t := &tool{
		fset:    token.NewFileSet(),
		byName:  map[string]map[kind]bool{},
		aliases: map[string]ctxType{},
		clashes: map[string]bool{},
	}
	add := func(k kind, names []string) {
		for _, name := range names {
			if t.byName[name] == nil {
				t.byName[name] = map[kind]bool{}
			}
			t.byName[name][k] = true
		}
	}
	for k, names := range setters {
		add(k, names)
	}
	for _, k := range actionContexts {
		add(k, actionSetters)
	}
	for name, ct := range contextAliases {
		t.aliases[name] = ct
	}
	return t
}

// load parses the Go files under dir.
func (t *tool) load(dir string) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != dir && (name == "vendor" || name == "testdata" || name == "node_modules" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_templ.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		parsed, err := parser.ParseFile(t.fset, path, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v (skipped)\n", err)
			t.failed = true
			return nil
		}
		f := &file{path: path, src: src, ast: parsed, imports: map[string]string{}}
		for _, spec := range parsed.Imports {
			importPath, _ := strconv.Unquote(spec.Path.Value)
			local := importPath[strings.LastIndex(importPath, "/")+1:]
			if spec.Name != nil {
				local = spec.Name.Name
			}
			f.imports[local] = importPath
		}
		t.files = append(t.files, f)
		return nil
	})
}

// collectAliases records the type aliases of a callback context the files
// declare, such as type Ctx = *ctxform.Field[Order], aliases of aliases
// included.
func (t *tool) collectAliases() {
	for range 4 {
		for _, f := range t.files {
			for _, decl := range f.ast.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok || gen.Tok != token.TYPE {
					continue
				}
				for _, spec := range gen.Specs {
					ts := spec.(*ast.TypeSpec)
					if !ts.Assign.IsValid() || t.clashes[ts.Name.Name] {
						continue
					}
					ct, ok := t.typeOf(ts.Type, f)
					if !ok {
						continue
					}
					if known, seen := t.aliases[ts.Name.Name]; seen && known != ct {
						delete(t.aliases, ts.Name.Name)
						t.clashes[ts.Name.Name] = true
						continue
					}
					t.aliases[ts.Name.Name] = ct
				}
			}
		}
	}
}

// typeOf reports whether e, a type in f, is a callback context or its
// struct type.
func (t *tool) typeOf(e ast.Expr, f *file) (ctxType, bool) {
	switch x := e.(type) {
	case *ast.ParenExpr:
		return t.typeOf(x.X, f)
	case *ast.StarExpr:
		ct, ok := t.typeOf(x.X, f)
		if !ok || ct.pointer {
			return ctxType{}, false
		}
		return ctxType{kind: ct.kind, pointer: true}, true
	case *ast.IndexExpr:
		return t.typeOf(x.X, f)
	case *ast.IndexListExpr:
		return t.typeOf(x.X, f)
	case *ast.SelectorExpr:
		pkg, ok := x.X.(*ast.Ident)
		if !ok {
			return ctxType{}, false
		}
		if k, ok := contextStruct(f.imports[pkg.Name], x.Sel.Name); ok {
			return ctxType{kind: k}, true
		}
		ct, ok := t.aliases[x.Sel.Name]
		return ct, ok
	case *ast.Ident:
		// A dot import of the context's package.
		if k, ok := contextStruct(f.imports["."], x.Name); ok {
			return ctxType{kind: k}, true
		}
		ct, ok := t.aliases[x.Name]
		return ct, ok
	}
	return ctxType{}, false
}

// contextStruct reports whether name, declared by the package at
// importPath, is the struct type of a callback context.
func contextStruct(importPath, name string) (kind, bool) {
	switch {
	case strings.HasSuffix(importPath, "/core/context/ctxform") && name == "Field":
		return fieldContext, true
	case strings.HasSuffix(importPath, "/core/context/ctxform") && name == "FormSubmit":
		return formContext, true
	case strings.HasSuffix(importPath, "/core/context/ctxbase") && name == "Context":
		return bareContext, true
	case strings.HasSuffix(importPath, "/core/context/ctxdriver"):
		switch name {
		case "Table":
			return tableContext, true
		case "Column":
			return columnContext, true
		case "TableCell":
			return cellContext, true
		case "TableRow":
			return rowContext, true
		}
	case strings.HasSuffix(importPath, "/core/context/ctxtable") && name == "TableRowAction":
		return rowActionContext, true
	case strings.HasSuffix(importPath, "/core/context/ctxpanel") && name == "PanelPage":
		return pageContext, true
	case strings.HasSuffix(importPath, "/core/context/ctxpanel") && name == "PanelPageRecord":
		return recordPageContext, true
	case strings.HasSuffix(importPath, "/core/context/ctxwidget") && name == "Widget":
		return widgetContext, true
	case strings.HasSuffix(importPath, "/core/context/ctxaction") && name == "Action":
		return actionContext, true
	case strings.HasSuffix(importPath, "/core/context/ctxaction") && name == "RecordActionContext":
		return recordActionContext, true
	case strings.HasSuffix(importPath, "/core/context/ctxtable") && name == "Table":
		return tableActionContext, true
	case strings.HasSuffix(importPath, "/core/context/ctxpanel") && name == "PanelMenu":
		return menuContext, true
	case strings.HasSuffix(importPath, "/core/context/ctxnotification") && name == "Action":
		return notificationContext, true
	}
	return 0, false
}

// callbackContext returns the context among fn's parameters.
func (t *tool) callbackContext(fn *ast.FuncType, f *file) (kind, bool) {
	if fn.Params == nil {
		return 0, false
	}
	for _, param := range fn.Params.List {
		if ct, ok := t.typeOf(param.Type, f); ok && ct.pointer {
			return ct.kind, true
		}
	}
	return 0, false
}

// endsInError reports whether results' last result is an error.
func endsInError(results *ast.FieldList) bool {
	if results == nil || len(results.List) == 0 {
		return false
	}
	id, ok := results.List[len(results.List)-1].Type.(*ast.Ident)
	return ok && id.Name == "error"
}

func resultCount(results *ast.FieldList) int {
	n := 0
	for _, field := range results.List {
		n += max(len(field.Names), 1)
	}
	return n
}

type insert struct {
	offset int
	seq    int
	text   string
}

// edits are one file's changes.
type edits struct {
	t         *tool
	f         *file
	inserts   []insert
	rewritten int
	handFixes []string
}

func (e *edits) insertAt(pos token.Pos, text string) {
	e.inserts = append(e.inserts, insert{offset: e.t.fset.Position(pos).Offset, seq: len(e.inserts), text: text})
}

func (e *edits) handFix(pos token.Pos, format string, args ...any) {
	e.handFixes = append(e.handFixes, fmt.Sprintf("%s: %s", e.t.fset.Position(pos), fmt.Sprintf(format, args...)))
}

// literal gives lit, a callback given to setter, an error result.
func (e *edits) literal(lit *ast.FuncLit, setter string) {
	results := lit.Type.Results
	if results == nil || len(results.List) == 0 || endsInError(results) {
		return
	}
	n := resultCount(results)
	switch {
	case !results.Opening.IsValid():
		e.insertAt(results.List[0].Pos(), "(")
		e.insertAt(results.List[0].End(), ", error)")
	case len(results.List[0].Names) > 0:
		e.insertAt(results.Closing, ", _ error")
	default:
		e.insertAt(results.Closing, ", error")
	}
	e.rewritten++
	ast.Inspect(lit.Body, func(node ast.Node) bool {
		switch s := node.(type) {
		case *ast.FuncLit:
			// Its returns are its own.
			return false
		case *ast.ReturnStmt:
			switch len(s.Results) {
			case 0:
				// A naked return: the named results, a nil error among them.
			case n:
				e.insertAt(s.Results[n-1].End(), ", nil")
			default:
				e.handFix(s.Pos(), "%s callback returns its %d values from one call: return them with an error by hand", setter, n)
			}
		}
		return true
	})
}

// argument looks at arg, given to setter, which takes a callback on one of
// kinds, when it isn't a func literal. enclosing are the functions the call
// is in, innermost last.
func (e *edits) argument(arg ast.Expr, setter string, kinds map[kind]bool, enclosing []*ast.FuncType) {
	switch a := arg.(type) {
	case *ast.BasicLit, *ast.CompositeLit:
		return
	case *ast.Ident:
		if a.Name == "nil" || a.Name == "true" || a.Name == "false" {
			return
		}
		if fn, declared := e.lookupFunc(a.Name, enclosing); declared {
			if e.oldCallback(fn, kinds) {
				e.handFix(arg.Pos(), "%s is given %s, declared without an error result: add one by hand", setter, a.Name)
			}
			return
		}
	case *ast.CallExpr:
		// auth.AllowWhen builds an Authorize check with its error result
		// already.
		if sel, ok := a.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "AllowWhen" {
			return
		}
		// A callback built by a function of the file's, such as
		// when(true): what matters is the type the function returns.
		if name := identName(a.Fun); name != "" {
			if fn, declared := e.lookupFunc(name, enclosing); declared {
				var built *ast.FuncType
				if fn != nil && fn.Results != nil && len(fn.Results.List) == 1 {
					built, _ = fn.Results.List[0].Type.(*ast.FuncType)
				}
				if e.oldCallback(built, kinds) {
					e.handFix(arg.Pos(), "%s is given a callback %s builds without an error result: add one by hand", setter, name)
				}
				return
			}
		}
	}
	e.handFix(arg.Pos(), "%s is given %s, not a func literal: if it is a callback on %s, give it an error result by hand", setter, e.exprString(arg), kindList(kinds))
}

// lookupFunc returns the func type of name, a parameter of an enclosing
// function or a function the file declares, nil when it is of another type,
// and whether the file declares it.
func (e *edits) lookupFunc(name string, enclosing []*ast.FuncType) (*ast.FuncType, bool) {
	if fn, declared := paramFunc(name, enclosing); declared {
		return fn, true
	}
	return e.declaredFunc(name)
}

// oldCallback reports whether fn takes a callback context of kinds and
// returns no error: a callback the setters no longer take. A parameter or
// function of another type, or a callback that already returns an error,
// is no concern.
func (e *edits) oldCallback(fn *ast.FuncType, kinds map[kind]bool) bool {
	if fn == nil || fn.Results == nil || len(fn.Results.List) == 0 || endsInError(fn.Results) {
		return false
	}
	k, ok := e.t.callbackContext(fn, e.f)
	return ok && kinds[k]
}

// paramFunc looks name up among the parameters of the enclosing functions,
// innermost first. It returns the parameter's func type, nil for a
// parameter of another type, and whether one is named name.
func paramFunc(name string, enclosing []*ast.FuncType) (*ast.FuncType, bool) {
	for i := len(enclosing) - 1; i >= 0; i-- {
		for _, list := range []*ast.FieldList{enclosing[i].Params, enclosing[i].Results} {
			if list == nil {
				continue
			}
			for _, field := range list.List {
				for _, id := range field.Names {
					if id.Name == name {
						fn, _ := field.Type.(*ast.FuncType)
						return fn, true
					}
				}
			}
		}
	}
	return nil, false
}

// declaredFunc returns the type of the function or func literal variable
// named name in the file, if it declares one.
func (e *edits) declaredFunc(name string) (*ast.FuncType, bool) {
	var found *ast.FuncType
	ast.Inspect(e.f.ast, func(node ast.Node) bool {
		if found != nil {
			return false
		}
		switch d := node.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name.Name == name {
				found = d.Type
			}
		case *ast.AssignStmt:
			for i, lhs := range d.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Name == name && i < len(d.Rhs) {
					if lit, ok := d.Rhs[i].(*ast.FuncLit); ok {
						found = lit.Type
					}
				}
			}
		case *ast.ValueSpec:
			for i, id := range d.Names {
				if id.Name != name {
					continue
				}
				if fn, ok := d.Type.(*ast.FuncType); ok {
					found = fn
				} else if i < len(d.Values) {
					if lit, ok := d.Values[i].(*ast.FuncLit); ok {
						found = lit.Type
					}
				}
			}
		}
		return true
	})
	return found, found != nil
}

func (e *edits) exprString(x ast.Expr) string {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, e.t.fset, x); err != nil {
		return "?"
	}
	s := buf.String()
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i] + " ..."
	}
	return s
}

func kindList(kinds map[kind]bool) string {
	var names []string
	for k := range kinds {
		names = append(names, k.String())
	}
	sort.Strings(names)
	return strings.Join(names, " or ")
}

// wrapper reports decl when it is a method named like a setter whose
// callback takes the setter's context without an error result.
func (e *edits) wrapper(decl *ast.FuncDecl) {
	kinds := e.t.byName[decl.Name.Name]
	if decl.Recv == nil || kinds == nil || decl.Type.Params == nil {
		return
	}
	for _, param := range decl.Type.Params.List {
		fn, ok := param.Type.(*ast.FuncType)
		if !ok || fn.Results == nil || len(fn.Results.List) == 0 || endsInError(fn.Results) {
			continue
		}
		if k, ok := e.t.callbackContext(fn, e.f); ok && kinds[k] {
			e.handFix(decl.Name.Pos(), "%s takes a callback on %s without an error result: if it wraps Iridium's %s, give its callback one", decl.Name.Name, k, decl.Name.Name)
		}
	}
}

// rewrite works out f's edits.
func (t *tool) rewrite(f *file) *edits {
	e := &edits{t: t, f: f}
	var stack []ast.Node
	ast.Inspect(f.ast, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, node)
		switch n := node.(type) {
		case *ast.FuncDecl:
			e.wrapper(n)
		case *ast.CallExpr:
			// A generic setter may be called with its type arguments
			// (StateFnAs[time.Time](...)).
			fun := n.Fun
			switch x := fun.(type) {
			case *ast.IndexExpr:
				fun = x.X
			case *ast.IndexListExpr:
				fun = x.X
			}
			sel, ok := fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			kinds := t.byName[sel.Sel.Name]
			if kinds == nil {
				return true
			}
			// rules.InFn and the like are functions of another package,
			// not setters; one that takes such a callback is rewritten
			// too, but its other arguments are no concern.
			_, packageCall := f.imports[identName(sel.X)]
			// A setter takes one callback: beside a func literal, the
			// other arguments (ViewHookFn's position) are no callback.
			literal := false
			for _, arg := range n.Args {
				if _, ok := arg.(*ast.FuncLit); ok {
					literal = true
				}
			}
			for _, arg := range n.Args {
				lit, ok := arg.(*ast.FuncLit)
				if !ok {
					if !packageCall && !literal {
						e.argument(arg, sel.Sel.Name, kinds, enclosingFuncs(stack))
					}
					continue
				}
				if k, ok := t.callbackContext(lit.Type, f); ok && kinds[k] {
					e.literal(lit, sel.Sel.Name)
				}
			}
		}
		return true
	})
	return e
}

func identName(x ast.Expr) string {
	if id, ok := x.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// enclosingFuncs returns the types of the functions on stack, outermost
// first.
func enclosingFuncs(stack []ast.Node) []*ast.FuncType {
	var funcs []*ast.FuncType
	for _, node := range stack {
		switch fn := node.(type) {
		case *ast.FuncDecl:
			funcs = append(funcs, fn.Type)
		case *ast.FuncLit:
			funcs = append(funcs, fn.Type)
		}
	}
	return funcs
}

// apply returns f's source with e's inserts, gofmt-formatted.
func (e *edits) apply() ([]byte, error) {
	sort.Slice(e.inserts, func(i, j int) bool {
		if e.inserts[i].offset != e.inserts[j].offset {
			return e.inserts[i].offset > e.inserts[j].offset
		}
		return e.inserts[i].seq > e.inserts[j].seq
	})
	src := append([]byte(nil), e.f.src...)
	for _, ins := range e.inserts {
		src = append(src[:ins.offset], append([]byte(ins.text), src[ins.offset:]...)...)
	}
	return format.Source(src)
}

func (t *tool) run(dryRun bool, stdout, stderr io.Writer) int {
	t.collectAliases()
	rewritten, changedFiles, handFixes := 0, 0, 0
	for _, f := range t.files {
		e := t.rewrite(f)
		for _, line := range e.handFixes {
			fmt.Fprintln(stdout, line)
		}
		handFixes += len(e.handFixes)
		if len(e.inserts) == 0 {
			continue
		}
		out, err := e.apply()
		if err != nil {
			fmt.Fprintf(stderr, "%s: the rewrite doesn't parse, left as it was: %v\n", f.path, err)
			t.failed = true
			continue
		}
		rewritten += e.rewritten
		changedFiles++
		if dryRun {
			fmt.Fprintf(stdout, "%s: would rewrite %d callbacks\n", f.path, e.rewritten)
			continue
		}
		if err := os.WriteFile(f.path, out, 0o644); err != nil {
			fmt.Fprintln(stderr, err)
			t.failed = true
		}
	}
	verb := "rewrote"
	if dryRun {
		verb = "would rewrite"
	}
	fmt.Fprintf(stdout, "%s %d callbacks in %d files; %d places to fix by hand\n", verb, rewritten, changedFiles, handFixes)
	if t.failed {
		return 1
	}
	return 0
}
