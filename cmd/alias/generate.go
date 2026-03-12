package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"

	"github.com/iridiumgo/iridium/cmd/alias/templates"
	"github.com/iridiumgo/iridium/config"
)

func main() {
	var typeName = flag.String("type", "all", "TypeStr name to generate resource aliases for")
	var sourceFile = flag.String("source", "", "Source file containing the type (relative to project root)")
	var templatesFlag = flag.String("templates", "all", "Comma-separated list of templates to generate (forms,filters,tables,actions)")
	var groupFlag = flag.String("group", "resource", "Template group to generate (resource,admin,crud,all)")
	var driverFlag = flag.String("driver", "array", "Name of the driver to use for templates")
	var configPath = flag.String("config", "", "Path to the template config file")
	flag.Parse()

	root, _ := findProjectRoot()

	// Todo add checking for the flags and prevent bad runs

	if *typeName == "" {
		log.Fatal("Usage: resourcegen -type=TypeName [-source=path/from/root/to/type.go] [-templates=forms,filters,...]")
	}

	// Auto-detect current file from go:generate or use argument
	var filename string
	if goFile := os.Getenv("GOFILE"); goFile != "" {
		filename = goFile
	} else if len(flag.Args()) > 0 {
		filename = flag.Args()[0]
	} else {
		log.Fatal("Usage: resourcegen -type=TypeName [-source=path/from/root/to/type.go] [-templates=forms,filters,...] [file.go]")
	}

	// Read the template config
	var driverConfig *config.DriverTemplateConfig
	if configPath == nil || *configPath == "" {
		driverConfig = config.GetDefaultTemplateConfig(*driverFlag)
	} else {
		driverConfig = readTemplateConfigFile(*driverFlag, filepath.Join(root, *configPath))
	}

	if err := processFile(filename, *typeName, *sourceFile, *templatesFlag, *groupFlag, driverConfig); err != nil {
		log.Fatalf("Error processing %s: %v", filename, err)
	}

	outputFilename := strings.TrimSuffix(filename, ".go") + "_iridium.go"
	fmt.Printf("Generated resource aliases for %s in %s\n", *typeName, outputFilename)
}

func readTemplateConfigFile(driverFlag, configPath string) *config.DriverTemplateConfig {
	templateConfigs, err := config.ReadDriverTemplateConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to read template config: %v", err)
	}
	for _, c := range templateConfigs {
		if c.Name == driverFlag {
			return &c
		}
	}
	log.Fatalf("Template config for driver %s not found", driverFlag)
	return nil
}

func processFile(filename, typeName, sourceFile, templatesSelection, group string, driverConfig *config.DriverTemplateConfig) error {
	projectRoot, err := findProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %v", err)
	}

	isAnyType := strings.TrimSpace(typeName) == "any"

	var checkFile string
	if sourceFile != "" {
		checkFile = filepath.Join(projectRoot, sourceFile)
	} else {
		checkFile = filename
	}

	content, err := os.ReadFile(checkFile)
	if err != nil {
		return fmt.Errorf("failed to read source file %s: %v", checkFile, err)
	}

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, checkFile, content, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("failed to parse source file %s: %v", checkFile, err)
	}

	// If -type=any, we intentionally skip validating the type exists in a source file.
	if !isAnyType && !structExists(node, typeName) {
		return fmt.Errorf("struct %s not found in %s", typeName, checkFile)
	}

	// Determine which templates to use
	selectedTemplates := parseTemplateSelection(templatesSelection, group)
	if len(selectedTemplates) == 0 {
		return fmt.Errorf("no valid templates specified")
	}

	// Check if source and output are in the same directory
	var isSamePackage bool
	if sourceFile != "" {
		absSource, err := filepath.Abs(checkFile)
		if err != nil {
			return fmt.Errorf("failed to get abs path of source: %v", err)
		}
		absOutput, err := filepath.Abs(filename)
		if err != nil {
			return fmt.Errorf("failed to get abs path of output: %v", err)
		}
		// If the directories are the same, we are in the same package
		isSamePackage = filepath.Dir(absSource) == filepath.Dir(absOutput)
	} else {
		// If no source file is specified, we are parsing the file we are writing next to
		isSamePackage = true
	}

	// get the package info for the output file
	var outputPackageName string
	var sourcePackageImport, sourcePackageName string

	if sourceFile != "" {
		sourcePackageImport, sourcePackageName, err = getPackageInfo(checkFile, projectRoot)
		if err != nil {
			return fmt.Errorf("failed to get source package info: %v", err)
		}

		if _, err := os.Stat(filename); os.IsNotExist(err) {
			dir := filepath.Dir(filename)
			baseName := filepath.Base(dir)
			outputPackageName = baseName
		} else {
			outputContent, err := os.ReadFile(filename)
			if err != nil {
				return fmt.Errorf("failed to read output file %s: %v", filename, err)
			}

			outputFset := token.NewFileSet()
			outputNode, err := parser.ParseFile(outputFset, filename, outputContent, parser.ParseComments)
			if err != nil {
				return fmt.Errorf("failed to parse output file %s: %v", filename, err)
			}
			outputPackageName = outputNode.Name.Name
		}
	} else {
		outputPackageName = node.Name.Name
	}

	outputFilename := strings.TrimSuffix(filename, ".go") + "_iridium.go"

	// Collect all imports needed (preserving aliases)
	allImports := make(map[string]bool)
	for _, tmplName := range selectedTemplates {
		if tmplConfig, ok := templates.AllTemplates[tmplName]; ok {
			for _, imp := range tmplConfig.Imports {
				allImports[imp] = true
			}
			if tmplConfig.Name == "filter" || tmplConfig.Name == "table" {
				allImports[driverConfig.Path] = true
			}
		}
	}

	// Create the generated file content
	var result strings.Builder
	result.WriteString(fmt.Sprintf("// Code generated by iridium - DO NOT EDIT.\npackage %s\n\n", outputPackageName))

	// Add imports
	result.WriteString("import (\n")

	// Only import the source model package if it is NOT the same package
	// (and if we are not generating for 'any', since there is no source type to import)
	if !isAnyType && sourceFile != "" && !isSamePackage {
		result.WriteString(fmt.Sprintf("\t\"%s\"\n", sourcePackageImport))
	}

	// Sort imports for consistency
	var imports []string
	for imp := range allImports {
		imports = append(imports, imp)
	}
	sort.Strings(imports)

	for _, imp := range imports {
		// Check if import has an alias (contains space before the quote)
		if strings.Contains(imp, " ") {
			result.WriteString(fmt.Sprintf("\t%s\n", imp))
		} else {
			result.WriteString(fmt.Sprintf("\t\"%s\"\n", imp))
		}
	}

	result.WriteString(")\n\n")

	// Generate aliases
	var qualifiedTypeName string

	// If -type=any, force the generic type argument to be 'any'
	if isAnyType {
		qualifiedTypeName = "any"
	} else if sourceFile != "" && !isSamePackage {
		// Only prepend package name if it is NOT the same package
		qualifiedTypeName = sourcePackageName + "." + typeName
	} else {
		qualifiedTypeName = typeName
	}

	// Important: avoid generating identifiers literally named `any` in templates.
	// We keep the model type as `any`, but use "Any" as the local TypeName for symbol/type names.
	localTypeName := typeName
	if isAnyType {
		localTypeName = "Any"
	}

	if err := generateResourceAliases(&result, localTypeName, qualifiedTypeName, selectedTemplates, driverConfig); err != nil {
		return err
	}

	// Format the result
	formatted, err := format.Source([]byte(result.String()))
	if err != nil {
		return fmt.Errorf("failed to format generated code: %v", err)
	}

	return os.WriteFile(outputFilename, formatted, 0644)
}

func parseTemplateSelection(selection, group string) []string {
	// Group takes precedence
	if group != "" {
		if groupTemplates, ok := templates.TemplateGroups[group]; ok {
			return groupTemplates
		}
		log.Fatalf("Unknown template group: %s. Available groups: resource, admin, crud, all", group)
	}

	// If no group and no templates specified, default to "all"
	if selection == "" {
		return templates.TemplateGroups["all"]
	}

	// Parse individual templates
	parts := strings.Split(selection, ",")
	valid := make([]string, 0, len(parts))
	for _, p := range parts {
		name := strings.TrimSpace(p)
		if _, ok := templates.AllTemplates[name]; ok {
			valid = append(valid, name)
		} else {
			log.Printf("Warning: unknown template %q, skipping", name)
		}
	}

	// Always append the general for extras required for any template
	return valid
}

func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		goModFile := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(goModFile); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found")
		}
		dir = parent
	}
}

func getPackageInfo(filename, projectRoot string) (importPath, packageName string, err error) {
	goModContent, err := os.ReadFile(filepath.Join(projectRoot, "go.mod"))
	if err != nil {
		return "", "", err
	}

	lines := strings.Split(string(goModContent), "\n")
	var moduleName string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			moduleName = strings.TrimSpace(strings.TrimPrefix(line, "module"))
			break
		}
	}

	if moduleName == "" {
		return "", "", fmt.Errorf("module name not found in go.mod")
	}

	fileDir := filepath.Dir(filename)
	relPath, err := filepath.Rel(projectRoot, fileDir)
	if err != nil {
		return "", "", err
	}

	relPath = filepath.ToSlash(relPath)

	if relPath == "." {
		importPath = moduleName
	} else {
		importPath = moduleName + "/" + relPath
	}

	content, err := os.ReadFile(filename)
	if err != nil {
		return "", "", err
	}

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, content, parser.ParseComments)
	if err != nil {
		return "", "", err
	}

	packageName = node.Name.Name

	return importPath, packageName, nil
}

func structExists(node *ast.File, typeName string) bool {
	for _, decl := range node.Decls {
		if genDecl, ok := decl.(*ast.GenDecl); ok {
			for _, spec := range genDecl.Specs {
				if typeSpec, ok := spec.(*ast.TypeSpec); ok {
					if typeSpec.Name.Name == typeName {
						if _, isStruct := typeSpec.Type.(*ast.StructType); isStruct {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

func generateResourceAliases(w *strings.Builder, localTypeName, qualifiedTypeName string, selectedTemplates []string, driverConfig *config.DriverTemplateConfig) error {
	w.WriteString(fmt.Sprintf("// %s resource type aliases\n\n", localTypeName))

	for _, tmplName := range selectedTemplates {
		tmplConfig, ok := templates.AllTemplates[tmplName]
		if !ok {
			continue
		}

		tmpl, err := template.New(tmplName).Parse(tmplConfig.Template)
		if err != nil {
			return fmt.Errorf("failed to parse %s template: %v", tmplName, err)
		}

		type DataConfig struct {
			TypeName          string
			QualifiedTypeName string
			Option1           string
			Option2           string
			Option3           string
		}
		var data DataConfig
		if driverConfig.Generic {
			data = DataConfig{
				TypeName:          localTypeName,
				QualifiedTypeName: qualifiedTypeName,
				Option1:           fmt.Sprintf("%s[%s]", driverConfig.SearchQueryName, qualifiedTypeName),
				Option2:           fmt.Sprintf("%s[%s]", driverConfig.SortQueryName, qualifiedTypeName),
				Option3:           fmt.Sprintf("%s[%s]", driverConfig.FilterQueryName, qualifiedTypeName),
			}
		} else {
			data = DataConfig{
				TypeName:          localTypeName,
				QualifiedTypeName: qualifiedTypeName,
				Option1:           fmt.Sprintf("%s", driverConfig.SearchQueryName),
				Option2:           fmt.Sprintf("%s", driverConfig.SortQueryName),
				Option3:           fmt.Sprintf("%s", driverConfig.FilterQueryName),
			}
		}

		if err := tmpl.Execute(w, data); err != nil {
			return fmt.Errorf("failed to execute %s template: %v", tmplName, err)
		}
		w.WriteString("\n")
	}

	return nil
}
