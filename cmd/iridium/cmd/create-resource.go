package cmd

import (
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// resourceNamePattern accepts the names that make a plain directory under
// ./iridium/resources and a conventional Go package name.
var resourceNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

var CreateResourceCmd = &cobra.Command{
	Use:   "make:resource ModelName [ModelPath] [ResourceName]",
	Short: "Generate a new Iridium resource for a model",
	Long:  `Scaffold a new resource directory and boilerplate files for a given model.`,
	Args:  cobra.RangeArgs(1, 3),
	RunE: func(cmd *cobra.Command, args []string) error {
		modelName := args[0]
		if !token.IsIdentifier(modelName) || !token.IsExported(modelName) {
			return fmt.Errorf("model name %q must be an exported Go type name, such as User", modelName)
		}

		modelPath := "./models/" + strings.ToLower(modelName) + ".go"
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

		resourceDir := filepath.Join("./iridium/resources", resourceName+"_resource")

		// Create directory
		if err := os.MkdirAll(resourceDir, 0755); err != nil {
			return fmt.Errorf("failed to create resource directory: %w", err)
		}

		// Templates for each file
		files := map[string]string{
			"resource.go": resourceTemplate,
			"view.go":     viewTemplate,
			"create.go":   createTemplate,
			"edit.go":     editTemplate,
		}

		for name, tpl := range files {
			path := filepath.Join(resourceDir, name)
			if err := writeTemplate(path, tpl, map[string]string{
				"ModelName":    modelName,
				"ModelPath":    modelPath,
				"ResourceName": resourceName,
				"TitleName":    cases.Title(language.English).String(resourceName),
			}); err != nil {
				return err
			}
		}

		fmt.Printf("✅ Created resource '%s' at %s\n", resourceName, resourceDir)
		return nil
	},
}

func writeTemplate(path, tpl string, data any) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	t := template.Must(template.New("").Parse(tpl))
	return t.Execute(f, data)
}

// Templates
const resourceTemplate = `package {{.ResourceName}}_resource

import (
	"{{.ModelPath}}"
	"github.com/iridiumgo/iridium/core/resource"
)

func {{.ModelName}}Resource() *resource.Resource {
	return resource.New("{{.ResourceName}}", &models.{{.ModelName}}{})
}
`

const viewTemplate = `package {{.ResourceName}}_resource

import "github.com/iridiumgo/iridium/core/view"

func View() *view.View {
	return view.New().Title("{{.TitleName}} View")
}
`

const createTemplate = `package {{.ResourceName}}_resource

import "github.com/iridiumgo/iridium/core/form"

func Create() *form.Form {
	return form.New().Title("Create {{.TitleName}}")
}
`

const editTemplate = `package {{.ResourceName}}_resource

import "github.com/iridiumgo/iridium/core/form"

func Edit() *form.Form {
	return form.New().Title("Edit {{.TitleName}}")
}
`
