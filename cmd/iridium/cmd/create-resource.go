package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/template"

	"github.com/goiridium/iridium/internal/words"
	"github.com/spf13/cobra"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// resourceNamePattern accepts the names that make a plain directory under
// the resources directory and a conventional Go package name.
var resourceNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// templateIdentifiers are the names the resource templates use, for packages,
// functions and variables; a model package with one of these names is imported
// under another name.
var templateIdentifiers = map[string]bool{
	"ctxpanel": true, "driver": true, "slicedriver": true, "records": true,
	"gormdriver": true, "gorm": true, "db": true,
	"ctxform": true, "enum": true, "form": true, "icons": true,
	"panel": true, "resource": true, "table": true, "ctxbase": true,
	"ctxtable": true, "notification": true, "pages": true, "open": true,
	"edit": true, "view": true, "list": true, "create": true,
}

// resourceDrivers are the drivers --driver chooses from: the driver.go each
// writes, and what the resource's functions take to build it.
var resourceDrivers = map[string]struct{ template, param, arg string }{
	"slice": {template: sliceDriverTemplate},
	"gorm":  {template: gormDriverTemplate, param: "db *gorm.DB", arg: "db"},
}

var CreateResourceCmd = &cobra.Command{
	Use:   "make:resource ModelName [ModelPath] [ResourceName]",
	Short: "Generate a new Iridium resource for a model",
	Long: `Scaffold a new resource directory and boilerplate files for a given model.

ModelPath is the Go file that declares the model struct (default
./models/<modelname>.go) and ResourceName the resource's package (default the
model name in lower case). The files are written to
<dir>/resources/<ResourceName>_resource, where --dir is the path given to
init (default ./iridium).

The resource keeps its records in memory while the app runs. With
--driver gorm it keeps them in a database: its New takes your *gorm.DB.`,
	Args: cobra.RangeArgs(1, 3),
	RunE: func(cmd *cobra.Command, args []string) error {
		modelName := args[0]
		if !token.IsIdentifier(modelName) || !token.IsExported(modelName) {
			return fmt.Errorf("model name %q must be an exported Go type name, such as User", modelName)
		}

		modelPath := filepath.Join("models", strings.ToLower(modelName)+".go")
		if len(args) > 1 {
			modelPath = args[1]
		}

		// The resource's title is its name in words, or else the model's.
		resourceName, title := strings.ToLower(modelName), words.Title(modelName)
		if len(args) > 2 {
			resourceName = args[2]
			title = cases.Title(language.English).String(strings.ReplaceAll(resourceName, "_", " "))
		}
		if !resourceNamePattern.MatchString(resourceName) {
			return fmt.Errorf("resource name %q names a package: use lower-case letters, digits and underscores, starting with a letter", resourceName)
		}

		importPath, packageName, source, err := modelPackage(modelPath, modelName)
		if err != nil {
			return err
		}
		qualifier := packageName
		importSpec := strconv.Quote(importPath)
		if templateIdentifiers[packageName] {
			qualifier = "model"
		}
		if qualifier != path.Base(importPath) {
			importSpec = qualifier + " " + importSpec
		}

		driverName, err := cmd.Flags().GetString("driver")
		if err != nil {
			return err
		}
		driver, ok := resourceDrivers[driverName]
		if !ok {
			return fmt.Errorf("unknown driver %q: use slice (records in memory) or gorm (a database)", driverName)
		}

		baseDir, err := cmd.Flags().GetString("dir")
		if err != nil {
			return err
		}
		resourceDir := filepath.Join(baseDir, "resources", resourceName+"_resource")

		// Templates for each file
		files := []struct{ name, template string }{
			{"driver.go", driver.template},
			{"resource.go", resourceTemplate},
		}

		// The files are usually edited after the first run, so a second run
		// for the same resource only replaces them when asked to.
		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			return err
		}
		if !force {
			for _, file := range files {
				path := filepath.Join(resourceDir, file.name)
				if _, err := os.Lstat(path); err == nil {
					return fmt.Errorf("%s already exists; run make:resource with --force to overwrite the resource's files", path)
				} else if !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
		}

		// Create directory
		if err := os.MkdirAll(resourceDir, 0755); err != nil {
			return fmt.Errorf("failed to create resource directory: %w", err)
		}

		data := map[string]string{
			"Package":     resourceName + "_resource",
			"ModelName":   modelName,
			"Source":      source,
			"ModelImport": importSpec,
			"Model":       qualifier + "." + modelName,
			"TitleName":   title,
			"ModelTitle":  words.Title(modelName),
			"ModelWords":  words.Sentence(modelName),
			// Within a sentence: "blog post", "API key".
			"ModelNoun":   strings.TrimPrefix(words.Sentence("a_"+modelName), "A "),
			"DriverParam": driver.param,
			"DriverArg":   driver.arg,
		}
		for _, file := range files {
			path := filepath.Join(resourceDir, file.name)
			if err := writeTemplate(path, file.template, data); err != nil {
				return err
			}
		}

		fmt.Printf("✅ Created resource '%s' at %s\n", resourceName, resourceDir)
		return nil
	},
}

func init() {
	CreateResourceCmd.Flags().Bool("force", false, "overwrite the resource's files when they already exist")
	CreateResourceCmd.Flags().String("driver", "slice", "where the records are kept: slice (in memory) or gorm (a database)")
	CreateResourceCmd.Flags().String("dir", "./iridium", "the Iridium directory, the path given to init; the resource is written under its resources directory")
}

// modelPackage reads the file that declares the model and returns the import
// path and name of its package, the import path coming from the go.mod above
// the file, and the file's path from the module root (the alias generator's
// -source).
func modelPackage(modelPath, modelName string) (importPath, packageName, source string, err error) {
	abs, err := filepath.Abs(modelPath)
	if err != nil {
		return "", "", "", err
	}
	file, err := parser.ParseFile(token.NewFileSet(), abs, nil, parser.SkipObjectResolution)
	if err != nil {
		return "", "", "", fmt.Errorf("reading the model %s (pass the file that declares it as ModelPath): %w", modelName, err)
	}
	if file.Name.Name == "main" {
		return "", "", "", fmt.Errorf("%s is in package main, which the resource can't import; move the model to its own package", modelPath)
	}
	if !declaresStruct(file, modelName) {
		return "", "", "", fmt.Errorf("%s declares no struct type %s", modelPath, modelName)
	}

	dir := filepath.Dir(abs)
	moduleDir, modulePath, err := findModule(dir)
	if err != nil {
		return "", "", "", err
	}
	rel, err := filepath.Rel(moduleDir, dir)
	if err != nil {
		return "", "", "", err
	}
	importPath = modulePath
	if rel != "." {
		importPath += "/" + filepath.ToSlash(rel)
	}
	source, err = filepath.Rel(moduleDir, abs)
	if err != nil {
		return "", "", "", err
	}
	return importPath, file.Name.Name, filepath.ToSlash(source), nil
}

func declaresStruct(file *ast.File, name string) bool {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			if typeSpec, ok := spec.(*ast.TypeSpec); ok && typeSpec.Name.Name == name {
				_, isStruct := typeSpec.Type.(*ast.StructType)
				return isStruct
			}
		}
	}
	return false
}

// findModule walks up from dir to the nearest go.mod and returns its
// directory and module path.
func findModule(dir string) (moduleDir, modulePath string, err error) {
	for {
		content, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			for _, line := range strings.Split(string(content), "\n") {
				line, _, _ = strings.Cut(line, "//")
				if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module"); ok && rest != strings.TrimLeft(rest, " \t") {
					path := strings.TrimSpace(rest)
					if unquoted, err := strconv.Unquote(path); err == nil {
						path = unquoted
					}
					return dir, path, nil
				}
			}
			return "", "", fmt.Errorf("%s has no module line", filepath.Join(dir, "go.mod"))
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", "", errors.New("the model is not inside a Go module (no go.mod above it)")
		}
		dir = parent
	}
}

// writeTemplate renders a template, formats the Go source and writes it.
func writeTemplate(path, tpl string, data any) error {
	t, err := template.New(filepath.Base(path)).Parse(tpl)
	if err != nil {
		return err
	}
	var source bytes.Buffer
	if err := t.Execute(&source, data); err != nil {
		return err
	}
	formatted, err := format.Source(source.Bytes())
	if err != nil {
		return fmt.Errorf("formatting %s: %w", path, err)
	}
	return os.WriteFile(path, formatted, 0o644)
}

// Templates
const sliceDriverTemplate = `package {{.Package}}

import (
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"

	{{.ModelImport}}
)

// records holds the {{.TitleName}} records in memory while the app runs.
var records []{{.Model}}

var recordsDriver = slicedriver.New(&records, nil)

// Driver is the driver every table, form and page of this resource uses.
// Create it once and share it: the slice driver locks the slice and numbers
// new records itself, so a second driver on the same slice would clash with
// the first. To keep the records somewhere else, return another driver here;
// make:resource --driver gorm writes one for a database.
func Driver() driver.IDriver[{{.Model}}] {
	return recordsDriver
}
`

const gormDriverTemplate = `package {{.Package}}

import (
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"gorm.io/gorm"

	{{.ModelImport}}
)

// Driver is the driver every table, form and page of this resource uses. It
// keeps the {{.TitleName}} records in db, in the model's table: create it with
// db.AutoMigrate(&{{.Model}}{}) or a migration of your own. Scopes, filters
// and searches of your own go here (WithGlobalQuery, WithFilter, WithSearch).
func Driver(db *gorm.DB) driver.IDriver[{{.Model}}] {
	return gormdriver.New[{{.Model}}](db)
}
`

const resourceTemplate = `//go:generate go run github.com/goiridium/iridium/cmd/alias -type={{.ModelName}} -source={{.Source}}
package {{.Package}}

import (
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	{{- if .DriverArg}}
	"gorm.io/gorm"
	{{- end}}

	{{.ModelImport}}
)

// go generate writes typed helpers for {{.Model}} into this package
// (Table, Form, TextColumn("Name"), FormInput("Name"), ListPage, ...); run
// iridium prune:aliases once the code compiles. Don't declare those names
// here.

// ListTable lists the records. Add a column for each field to show, for
// example TextColumn("Name").
func ListTable({{.DriverParam}}) *{{.ModelName}}Table {
	return Table(Driver({{.DriverArg}})).
		Columns().
		EmptyMessage("No records found. Use Create to add one.")
}

// RecordForm is used by the create and edit pages. Add a field for each
// model field to edit, for example FormInput("Name").
func RecordForm({{.DriverParam}}) *{{.ModelName}}Form {
	return Form(Driver({{.DriverArg}})).
		Schema()
}

// Details is what the view page shows. Add a display field for each value to
// show, for example DisplayText("Name") or DisplayBadge("Status"). Display
// fields show values and are never saved.
func Details({{.DriverParam}}) *{{.ModelName}}Form {
	return Form(Driver({{.DriverArg}})).
		Schema()
}

// New is the {{.TitleName}} resource: one page in the sidebar, which lists the
// records. Its Create button opens the create page, and clicking a row opens
// that record's edit page. Add it to a panel with PanelItems.
func New({{.DriverParam}}) {{.ModelName}}Resource {
	// Saving the edit form says so and stays on the page.
	editForm := RecordForm({{.DriverArg}}).
		SuccessNotification(notification.New("Saved").Success())
	edit := EditPage(editForm).
		Title("Edit {{.ModelTitle}}").
		Description("Edit this {{.ModelNoun}}.")

	view := ViewPage(Details({{.DriverArg}})).
		Title("{{.ModelTitle}}").
		Description("View {{.ModelNoun}} details.").
		HeaderActions(
			RecordAction("Edit").Callback(func(ctx *ctxpanel.PanelPageRecord[{{.Model}}]) error {
				return open(&ctx.Context, edit)
			}),
		)

	table := ListTable({{.DriverArg}}).
		ClickRecordPage(edit).
		RowActions(
			RowAction("View").Outline().Callback(func(ctx *ctxtable.TableRowAction[{{.Model}}]) error {
				return open(&ctx.Context, view)
			}),
			RowAction("Edit").Outline().Callback(func(ctx *ctxtable.TableRowAction[{{.Model}}]) error {
				return open(&ctx.Context, edit)
			}),
		)
	list := ListPage(table).
		Title("{{.TitleName}}").
		Description("Every {{.ModelNoun}}.")

	// Saving a new record says so and goes back to the list, which shows it.
	// To add many in a row, delete AfterAction (and the ctxform import): the
	// page then stays open, with an empty form.
	createForm := RecordForm({{.DriverArg}}).
		SuccessNotification(notification.New("{{.ModelWords}} created").Success()).
		AfterAction(func(ctx *ctxform.FormSubmit[{{.Model}}]) error {
			return open(&ctx.Context, list)
		})
	create := CreatePage(createForm).
		Title("Create {{.ModelTitle}}").
		Description("Add a new {{.ModelNoun}}.")
	list.HeaderActions(
		Action("Create").Callback(func(ctx *ctxpanel.PanelPage) error {
			return open(&ctx.Context, create)
		}),
	)

	return Resource("{{.TitleName}}").
		// Its icon in the sidebar: any of lucide.dev/icons, by its Go name
		// ("circle-user" is icons.CircleUser). Without one, the collapsed
		// sidebar shows the name's first letter.
		NavIcon(icons.Layers).
		// One entry in the sidebar, which opens the list: NavHidden keeps the
		// pages from being listed beneath it.
		Pages(list.NavHidden(), create.NavHidden(), view, edit)
}

// open goes to one of the resource's pages. A record page's {id} comes from
// the current request: on .../7/view, edit is .../7/edit.
func open(ctx *ctxbase.Context, page pages.IPanelPage) error {
	url, err := page.URL(ctx.Request)
	if err != nil {
		return err
	}
	ctx.Redirect(url)
	return nil
}
`
