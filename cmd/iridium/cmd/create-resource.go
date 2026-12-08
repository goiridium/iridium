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

	"github.com/spf13/cobra"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// resourceNamePattern accepts the names that make a plain directory under
// the resources directory and a conventional Go package name.
var resourceNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// templateIdentifiers are the package names the resource templates use; a
// model package with one of these names is imported under another name.
var templateIdentifiers = map[string]bool{
	"ctxform": true, "driver": true, "enum": true, "form": true,
	"panel": true, "resource": true, "table": true,
}

var CreateResourceCmd = &cobra.Command{
	Use:   "make:resource ModelName [ModelPath] [ResourceName]",
	Short: "Generate a new Iridium resource for a model",
	Long: `Scaffold a new resource directory and boilerplate files for a given model.

ModelPath is the Go file that declares the model struct (default
./models/<modelname>.go) and ResourceName the resource's package (default the
model name in lower case). The files are written to
<dir>/resources/<ResourceName>_resource, where --dir is the path given to
init (default ./iridium).`,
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

		resourceName := strings.ToLower(modelName)
		if len(args) > 2 {
			resourceName = args[2]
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

		baseDir, err := cmd.Flags().GetString("dir")
		if err != nil {
			return err
		}
		resourceDir := filepath.Join(baseDir, "resources", resourceName+"_resource")

		// Templates for each file
		files := []struct{ name, template string }{
			{"resource.go", resourceTemplate},
			{"view.go", viewTemplate},
			{"create.go", createTemplate},
			{"edit.go", editTemplate},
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
			"TitleName":   cases.Title(language.English).String(strings.ReplaceAll(resourceName, "_", " ")),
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
const resourceTemplate = `//go:generate go run github.com/goiridium/iridium/cmd/alias -type={{.ModelName}} -source={{.Source}}
package {{.Package}}

import (
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"

	{{.ModelImport}}
)

// New is the admin section for {{.Model}}: a table of the records and pages
// to view, create and edit one. Pass the driver that stores them, for example
// gormdriver.New[{{.Model}}]() once gormdriver.SetGlobalDB has run, and add
// the resource to a panel with PanelItems.
//
// go generate writes typed helpers for {{.Model}} into this package
// (TextColumn("Name"), FormInput("Name"), ...); run iridium prune:aliases once
// the code compiles. The helpers take names such as Form, Table and
// {{.ModelName}}Resource, so don't declare those here.
func New(d driver.IDriver[{{.Model}}]) *resource.BaseResource[{{.Model}}] {
	view, edit := View(d), Edit(d)
	view.HeaderActions(EditButton(edit))
	return resource.New[{{.Model}}]("{{.TitleName}}").
		Pages(List(d, view), view, Create(d), edit)
}

// List is the resource's first page: the table of records. Clicking a row
// opens that record's view page.
func List(d driver.IDriver[{{.Model}}], view *pages.PanelFormRecordPage[{{.Model}}]) *pages.PanelTablePage[{{.Model}}] {
	return pages.NewPanelTablePage[{{.Model}}]("List", "", ListTable(d).ClickRecordPage(view)).
		Title("{{.TitleName}}")
}

// ListTable lists the records. Add a column for each field to show, for
// example TextColumn("Name").
func ListTable(d driver.IDriver[{{.Model}}]) *table.TableDefinition[{{.Model}}] {
	return table.New[{{.Model}}](d).
		Columns()
}

// RecordForm is used by the create and edit pages. Add a field for each
// model field to edit, for example FormInput("Name").
func RecordForm(d driver.IDriver[{{.Model}}]) *form.FormDefinitionResolvable[{{.Model}}] {
	return form.New[{{.Model}}](d).
		Schema()
}
`

const viewTemplate = `package {{.Package}}

import (
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"

	{{.ModelImport}}
)

// View shows one record.
func View(d driver.IDriver[{{.Model}}]) *pages.PanelFormRecordPage[{{.Model}}] {
	return pages.NewPanelFormRecordPage[{{.Model}}]("View", "{id}/view", Details(d)).
		Title("{{.TitleName}}").
		Operation(enum.FormOperationView.String()).
		TabHidden()
}

// Details is what the view page shows. Add a display field for each value to
// show, for example DisplayText("Name") or DisplayBadge("Status"). Display
// fields show values and are never saved.
func Details(d driver.IDriver[{{.Model}}]) *form.FormDefinitionResolvable[{{.Model}}] {
	return form.New[{{.Model}}](d).
		Schema()
}
`

const createTemplate = `package {{.Package}}

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"

	{{.ModelImport}}
)

// Create adds a record.
func Create(d driver.IDriver[{{.Model}}]) *pages.PanelFormPage[{{.Model}}] {
	f := RecordForm(d).Action(func(ctx *ctxform.FormSubmit[{{.Model}}]) error {
		_, err := ctx.Save()
		return err
	})
	return pages.NewPanelFormPage[{{.Model}}]("Create", "create", f).
		Title("Create {{.TitleName}}").
		Operation(enum.FormOperationCreate.String())
}
`

const editTemplate = `package {{.Package}}

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"

	{{.ModelImport}}
)

// Edit changes a record.
func Edit(d driver.IDriver[{{.Model}}]) *pages.PanelFormRecordPage[{{.Model}}] {
	f := RecordForm(d).Action(func(ctx *ctxform.FormSubmit[{{.Model}}]) error {
		_, err := ctx.Save()
		return err
	})
	return pages.NewPanelFormRecordPage[{{.Model}}]("Edit", "{id}/edit", f).
		Title("Edit {{.TitleName}}").
		Operation(enum.FormOperationEdit.String()).
		TabHidden()
}

// EditButton is the view page's Edit button: it opens the same record's edit
// page.
func EditButton(edit *pages.PanelFormRecordPage[{{.Model}}]) *page.HeaderRecordAction[{{.Model}}] {
	return page.NewHeaderRecordAction[{{.Model}}]("Edit").
		Callback(func(ctx *ctxpanel.PanelPageRecord[{{.Model}}]) error {
			url, err := edit.URL(ctx.Request) // {id} comes from the view page's route
			if err != nil {
				return err
			}
			ctx.Redirect(url)
			return nil
		})
}
`
