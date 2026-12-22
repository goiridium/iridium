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
	"regexp"
	"slices"
	"sort"
	"strings"
	"text/template"

	"github.com/goiridium/iridium/cmd/alias/templates"
)

const usage = "Usage: go run github.com/goiridium/iridium/cmd/alias -type=TypeName [-source=path/from/root/to/type.go] [-group=resource | -templates=form,table,...] [-refs] [file.go]"

func main() {
	var typeName = flag.String("type", "", "the struct type to generate aliases for (required); any for aliases over any")
	var sourceFile = flag.String("source", "", "the file declaring the type, relative to the module root (default: the file generated for)")
	var templatesFlag = flag.String("templates", "", "comma-separated templates to generate instead of a group: "+strings.Join(sortedKeys(templates.AllTemplates), ", "))
	var groupFlag = flag.String("group", "", "the template group to generate: "+strings.Join(sortedKeys(templates.TemplateGroups), ", ")+" (default resource)")
	var refsFlag = flag.Bool("refs", false, "also generate F refs naming the type's fields (FName); the aliases then refuse, when compiled, a ref on another model or a switch's ref to a non-bool, and still take strings")
	flag.Parse()

	if *typeName == "" {
		log.Fatal(usage)
	}
	if *templatesFlag != "" && *groupFlag != "" {
		log.Fatal("pass -group or -templates, not both. " + usage)
	}

	// Auto-detect current file from go:generate or use argument
	var filename string
	if goFile := os.Getenv("GOFILE"); goFile != "" {
		filename = goFile
	} else if len(flag.Args()) > 0 {
		filename = flag.Args()[0]
	} else {
		log.Fatal(usage)
	}

	if err := processFile(filename, *typeName, *sourceFile, *templatesFlag, *groupFlag, *refsFlag); err != nil {
		log.Fatalf("Error processing %s: %v", filename, err)
	}

	outputFilename := strings.TrimSuffix(filename, ".go") + "_iridium.go"
	fmt.Printf("Generated resource aliases for %s in %s\n", *typeName, outputFilename)
}

func processFile(filename, typeName, sourceFile, templatesSelection, group string, withRefs bool) error {
	projectRoot, err := findProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %v", err)
	}

	isAnyType := strings.TrimSpace(typeName) == "any"
	if isAnyType && withRefs {
		return fmt.Errorf("-refs needs a struct type: any has no fields")
	}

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
	selectedTemplates, err := parseTemplateSelection(templatesSelection, group)
	if err != nil {
		return err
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
		}
	}

	if withRefs {
		allImports[refsImport] = true
	}

	// Sort imports for consistency
	var imports []string
	for imp := range allImports {
		imports = append(imports, imp)
	}
	sort.Strings(imports)

	// An Iridium import whose name the package already declares (a
	// package-level columns or pages) is imported as ir<name>, and the
	// generated code says so.
	taken, err := packageLevelNames(filepath.Dir(outputFilename), outputPackageName, outputFilename)
	if err != nil {
		return err
	}
	renames := map[string]string{}
	importNames := map[string]bool{}
	for i, imp := range imports {
		name, path := importName(imp)
		if taken[name] {
			renames[name] = "ir" + name
			imports[i] = "ir" + name + " \"" + path + "\""
			name = "ir" + name
		}
		importNames[name] = true
	}

	// Only import the source model package if it is NOT the same package
	// (and if we are not generating for 'any', since there is no source type to import).
	// It takes another name when an Iridium import or the package has its
	// name: a model package called pages, beside Iridium's pages.
	sourceQualifier := sourcePackageName
	var sourceImport string
	if !isAnyType && sourceFile != "" && !isSamePackage {
		if importNames[sourcePackageName] || taken[sourcePackageName] {
			sourceQualifier = sourcePackageName + "model"
			sourceImport = fmt.Sprintf("%s \"%s\"", sourceQualifier, sourcePackageImport)
		} else {
			sourceImport = fmt.Sprintf("\"%s\"", sourcePackageImport)
		}
		importNames[sourceQualifier] = true
	}

	// Generate aliases
	var qualifiedTypeName string

	// If -type=any, force the generic type argument to be 'any'
	if isAnyType {
		qualifiedTypeName = "any"
	} else if sourceFile != "" && !isSamePackage {
		// Only prepend package name if it is NOT the same package
		qualifiedTypeName = sourceQualifier + "." + typeName
	} else {
		qualifiedTypeName = typeName
	}

	// Important: avoid generating identifiers literally named `any` in templates.
	// We keep the model type as `any`, but use "Any" as the local TypeName for symbol/type names.
	localTypeName := typeName
	if isAnyType {
		localTypeName = "Any"
	}

	// The refs come first: the keys they write are what the aliases take,
	// and the field types the keys spell can need imports of their own.
	keys := aliasKeys{Key: "ref.Key", BoolKey: "ref.Key"}
	var refs string
	var typeImports []string
	if withRefs {
		qualify := func(name string) string {
			if sourceFile != "" && !isSamePackage {
				return sourceQualifier + "." + name
			}
			return name
		}
		added := map[string]string{}
		importAs := func(path, name string) string {
			for _, imp := range imports {
				if n, p := importName(imp); p == path {
					return n
				}
			}
			if path == sourcePackageImport && sourceImport != "" {
				return sourceQualifier
			}
			if n, ok := added[path]; ok {
				return n
			}
			candidate := name
			for i := 2; importNames[candidate] || taken[candidate]; i++ {
				candidate = fmt.Sprintf("%s%d", name, i)
			}
			importNames[candidate] = true
			added[path] = candidate
			// A standard library package is named for its last element;
			// any other is imported by name, whatever it declares.
			if first, _, _ := strings.Cut(path, "/"); !strings.Contains(first, ".") && candidate == path[strings.LastIndex(path, "/")+1:] {
				typeImports = append(typeImports, fmt.Sprintf("\"%s\"", path))
			} else {
				typeImports = append(typeImports, fmt.Sprintf("%s \"%s\"", candidate, path))
			}
			return candidate
		}
		sourceDir, err := filepath.Abs(filepath.Dir(checkFile))
		if err != nil {
			return fmt.Errorf("failed to get abs path of source: %v", err)
		}
		outputDir, err := filepath.Abs(filepath.Dir(filename))
		if err != nil {
			return fmt.Errorf("failed to get abs path of output: %v", err)
		}
		outputImport, err := packagePath(outputDir, projectRoot)
		if err != nil {
			return fmt.Errorf("failed to get output package info: %v", err)
		}
		model := readPackage(sourceDir, sourcePackageImport)
		model.add(node)
		speller := &typeSpeller{
			packageReader: &packageReader{dir: sourceDir, read: map[string]*sourcePackage{}},
			model:         scope{pkg: model, file: node},
			samePackage:   isSamePackage,
			qualify:       qualify,
			importAs:      importAs,
			output:        outputImport,
		}
		if refs, keys.Key, keys.BoolKey, err = generateRefs(node, typeName, qualify, taken, speller); err != nil {
			return err
		}
		if keys.Key == "ref.Key" {
			// No key was written, so nothing uses the types spelled for one.
			typeImports = nil
		}
	}

	var aliases strings.Builder
	if err := generateResourceAliases(&aliases, localTypeName, qualifiedTypeName, selectedTemplates, keys); err != nil {
		return err
	}
	aliases.WriteString(refs)

	// Create the generated file content
	var result strings.Builder
	result.WriteString(fmt.Sprintf("// Code generated by iridium - DO NOT EDIT.\npackage %s\n\n", outputPackageName))
	result.WriteString("import (\n")
	if sourceImport != "" {
		result.WriteString("\t" + sourceImport + "\n")
	}
	sort.Strings(typeImports)
	for _, imp := range append(imports, typeImports...) {
		// Check if import has an alias (contains space before the quote)
		if strings.Contains(imp, " ") || strings.HasPrefix(imp, "\"") {
			result.WriteString(fmt.Sprintf("\t%s\n", imp))
		} else {
			result.WriteString(fmt.Sprintf("\t\"%s\"\n", imp))
		}
	}
	result.WriteString(")\n\n")

	code := aliases.String()
	for name, alias := range renames {
		code = regexp.MustCompile(`\b`+regexp.QuoteMeta(name)+`\.`).ReplaceAllLiteralString(code, alias+".")
	}
	result.WriteString(code)

	// Format the result
	formatted, err := format.Source([]byte(result.String()))
	if err != nil {
		return fmt.Errorf("failed to format generated code: %v", err)
	}

	return os.WriteFile(outputFilename, formatted, 0644)
}

// parseTemplateSelection returns the templates to generate: those named in
// selection, or else the group's (the resource group by default). The general
// template, which registers the model type the others build on, is always
// included.
func parseTemplateSelection(selection, group string) ([]string, error) {
	if strings.TrimSpace(selection) == "" {
		if group == "" {
			group = "resource"
		}
		groupTemplates, ok := templates.TemplateGroups[group]
		if !ok {
			return nil, fmt.Errorf("unknown template group %q; the groups are: %s", group, strings.Join(sortedKeys(templates.TemplateGroups), ", "))
		}
		return groupTemplates, nil
	}

	var selected []string
	for _, part := range strings.Split(selection, ",") {
		name := strings.TrimSpace(part)
		if _, ok := templates.AllTemplates[name]; !ok {
			return nil, fmt.Errorf("unknown template %q; the templates are: %s", name, strings.Join(sortedKeys(templates.AllTemplates), ", "))
		}
		if !slices.Contains(selected, name) {
			selected = append(selected, name)
		}
	}
	if !slices.Contains(selected, "general") {
		selected = append(selected, "general")
	}
	return selected, nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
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

// packagePath returns the import path of the package in dir.
func packagePath(dir, projectRoot string) (string, error) {
	goModContent, err := os.ReadFile(filepath.Join(projectRoot, "go.mod"))
	if err != nil {
		return "", err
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
		return "", fmt.Errorf("module name not found in go.mod")
	}

	relPath, err := filepath.Rel(projectRoot, dir)
	if err != nil {
		return "", err
	}

	relPath = filepath.ToSlash(relPath)

	if relPath == "." {
		return moduleName, nil
	}
	return moduleName + "/" + relPath, nil
}

func getPackageInfo(filename, projectRoot string) (importPath, packageName string, err error) {
	importPath, err = packagePath(filepath.Dir(filename), projectRoot)
	if err != nil {
		return "", "", err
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

// aliasKeys are the constraints the aliases that name a field take: ref.Key
// for any string type, or the unions writeKeys writes.
type aliasKeys struct {
	Key     string
	BoolKey string
}

func generateResourceAliases(w *strings.Builder, localTypeName, qualifiedTypeName string, selectedTemplates []string, keys aliasKeys) error {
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
			// Key and BoolKey constrain the name an alias takes.
			Key     string
			BoolKey string
		}
		data := DataConfig{
			TypeName:          localTypeName,
			QualifiedTypeName: qualifiedTypeName,
			Key:               keys.Key,
			BoolKey:           keys.BoolKey,
		}

		if err := tmpl.Execute(w, data); err != nil {
			return fmt.Errorf("failed to execute %s template: %v", tmplName, err)
		}
		w.WriteString("\n")
	}

	return nil
}

// importName returns the name a template import is known by (its alias, or
// the last element of its path) and its path.
func importName(imp string) (name, path string) {
	if alias, quoted, ok := strings.Cut(imp, " "); ok {
		return alias, strings.Trim(quoted, `"`)
	}
	path = strings.Trim(imp, `"`)
	return path[strings.LastIndex(path, "/")+1:], path
}

// packageLevelNames returns the names declared at package level by the Go
// files of package pkg in dir, other than the file being generated: an import
// of the same name in the generated file would not compile.
func packageLevelNames(dir, pkg, generated string) (map[string]bool, error) {
	names := map[string]bool{}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return names, nil
	}
	if err != nil {
		return nil, err
	}
	absGenerated, _ := filepath.Abs(generated)
	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if abs, _ := filepath.Abs(path); abs == absGenerated {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil || file.Name.Name != pkg {
			continue
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					names[d.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch sp := spec.(type) {
					case *ast.TypeSpec:
						names[sp.Name.Name] = true
					case *ast.ValueSpec:
						for _, n := range sp.Names {
							names[n.Name] = true
						}
					}
				}
			}
		}
	}
	return names, nil
}
