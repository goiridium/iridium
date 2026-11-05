package cmd

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// executePruneAliases runs prune:aliases through cobra, as the CLI does, and
// returns what it printed.
func executePruneAliases(t *testing.T, args ...string) (string, error) {
	t.Helper()
	t.Cleanup(func() {
		if err := PruneAliasesCmd.Flags().Set("dry-run", "false"); err != nil {
			t.Error(err)
		}
	})
	var out bytes.Buffer
	PruneAliasesCmd.SetArgs(args)
	PruneAliasesCmd.SetOut(&out)
	PruneAliasesCmd.SetErr(&out)
	err := PruneAliasesCmd.Execute()
	return out.String(), err
}

// generatedUsers stands in for the alias generator's output: helpers that
// reach different packages, one that leans on another, and the init function
// that registers the model.
const generatedUsers = generatedHeader + `
package users

import (
	"strings"
	"strconv"
	"unicode"
)

// Shout upper-cases s.
func Shout(s string) string { return strings.ToUpper(s) }

// Number formats n.
func Number(n int) string { return strconv.Itoa(n) }

// Loud is Shout with an exclamation mark.
func Loud(s string) string { return Shout(s) + "!" }

// Set is never called as a helper.
func Set(s string) string { return s }

// Space reports whether r is a space.
func Space(r rune) bool { return unicode.IsSpace(r) }

type Name = string

func init() { registered = true }
`

// writeModule lays out a module whose users package has a generated file,
// and returns its root.
func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files["go.mod"] = "module example.com/app\n\ngo 1.24\n"
	files["users/users_iridium.go"] = generatedUsers
	files["users/users.go"] = "//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=User\npackage users\n\nvar registered bool\n\ntype User struct{ Name string }\n"
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// declaredNames lists the top-level funcs and types file declares.
func declaredNames(t *testing.T, file string) []string {
	t.Helper()
	node, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
	if err != nil {
		t.Fatalf("%s doesn't parse after pruning: %v", file, err)
	}
	var names []string
	for name := range node.Scope.Objects {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func importPaths(t *testing.T, file string) []string {
	t.Helper()
	node, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, imp := range node.Imports {
		paths = append(paths, strings.Trim(imp.Path.Value, `"`))
	}
	return paths
}

// A helper survives when its own package uses it, when another package
// selects it, or when a surviving helper refers to it. The rest go, with the
// imports only they needed, and the file says how to get them back.
func TestPruneAliasesKeepsOnlyWhatTheModuleUses(t *testing.T) {
	root := writeModule(t, map[string]string{
		"users/page.go":    "package users\n\nvar title = Loud(\"users\")\n",
		"report/report.go": "package report\n\nimport u \"example.com/app/users\"\n\nvar n = u.Number(3)\n",
		// A method that shares a helper's name doesn't keep the helper.
		"users/builder.go": "package users\n\ntype builder struct{}\n\nfunc (builder) Set(string) {}\n\nfunc use(b builder) { b.Set(\"x\") }\n",
	})
	t.Chdir(root)

	out, err := executePruneAliases(t, "users")
	if err != nil {
		t.Fatalf("prune:aliases failed: %v\n%s", err, out)
	}
	file := filepath.Join(root, "users/users_iridium.go")
	if got, want := declaredNames(t, file), []string{"Loud", "Number", "Shout"}; !slices.Equal(got, want) {
		t.Errorf("kept %v, want %v", got, want)
	}
	if got, want := importPaths(t, file), []string{"strconv", "strings"}; !slices.Equal(got, want) {
		t.Errorf("imports %v, want %v", got, want)
	}
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(content, []byte(generatedHeader+"\n"+prunedNote+"\n")) {
		t.Errorf("pruned file doesn't start with the generated header and the prune note:\n%s", content)
	}
	if !bytes.Contains(content, []byte("func init()")) {
		t.Error("the init function that registers the model was removed")
	}
	if !strings.Contains(out, "kept 3 of 6 helpers") {
		t.Errorf("output %q doesn't report what was kept", out)
	}

	// Pruning again changes nothing and doesn't repeat the note.
	if _, err := executePruneAliases(t, "users"); err != nil {
		t.Fatal(err)
	}
	again, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, content) {
		t.Errorf("a second prune changed the file:\n%s", again)
	}
}

// A generated file checked out with \r\n line endings (git's autocrlf on
// Windows) still gets the note that tells a reader why a helper is missing.
// The note was put after the header's \n before the file was formatted, so
// such a file had none.
func TestPruneAliasesNotesThePruneInAFileWithCRLFLineEndings(t *testing.T) {
	root := writeModule(t, map[string]string{
		"users/page.go": "package users\n\nvar title = Loud(\"users\")\n",
	})
	file := filepath.Join(root, "users/users_iridium.go")
	if err := os.WriteFile(file, []byte(strings.ReplaceAll(generatedUsers, "\n", "\r\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)

	if out, err := executePruneAliases(t, "users"); err != nil {
		t.Fatalf("prune:aliases failed: %v\n%s", err, out)
	}
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(content, []byte(generatedHeader+"\n"+prunedNote+"\n")) {
		t.Errorf("pruned file doesn't start with the generated header and the prune note:\n%q", content)
	}
	if got, want := declaredNames(t, file), []string{"Loud", "Shout"}; !slices.Equal(got, want) {
		t.Errorf("kept %v, want %v", got, want)
	}
}

// A model package's name needn't match its directory, so an import of
// example.com/app/models used as model.User must stay.
func TestPruneAliasesKeepsImportsWhosePackageNameDiffersFromThePath(t *testing.T) {
	root := writeModule(t, map[string]string{
		"models/user.go": "package model\n\ntype User struct{ Name string }\n",
		"admin/admin.go": "package admin\n\nvar f = Fresh()\n",
		"admin/admin_iridium.go": generatedHeader + `
package admin

import (
	"example.com/app/models"
	"strings"
)

func Fresh() *model.User { return &model.User{} }

func Shout(s string) string { return strings.ToUpper(s) }
`,
	})
	t.Chdir(root)

	if out, err := executePruneAliases(t, "admin"); err != nil {
		t.Fatalf("prune:aliases failed: %v\n%s", err, out)
	}
	if got, want := importPaths(t, filepath.Join(root, "admin/admin_iridium.go")), []string{"example.com/app/models"}; !slices.Equal(got, want) {
		t.Errorf("imports %v, want %v", got, want)
	}
}

// A dot import makes every identifier in the importing file a possible use.
func TestPruneAliasesKeepsHelpersUsedThroughADotImport(t *testing.T) {
	root := writeModule(t, map[string]string{
		"report/report.go": "package report\n\nimport . \"example.com/app/users\"\n\nvar s = Space(' ')\n",
	})
	t.Chdir(root)

	if out, err := executePruneAliases(t, "users/users_iridium.go"); err != nil {
		t.Fatalf("prune:aliases failed: %v\n%s", err, out)
	}
	if got, want := declaredNames(t, filepath.Join(root, "users/users_iridium.go")), []string{"Space"}; !slices.Equal(got, want) {
		t.Errorf("kept %v, want %v", got, want)
	}
}

func TestPruneAliasesDryRunChangesNothing(t *testing.T) {
	root := writeModule(t, map[string]string{})
	t.Chdir(root)

	out, err := executePruneAliases(t, "--dry-run", "./...")
	if err != nil {
		t.Fatalf("prune:aliases failed: %v\n%s", err, out)
	}
	content, err := os.ReadFile(filepath.Join(root, "users/users_iridium.go"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != generatedUsers {
		t.Errorf("--dry-run changed the file:\n%s", content)
	}
	for _, name := range []string{"Loud", "Number", "Set", "Shout", "Space", "Name"} {
		if !strings.Contains(out, "remove "+name+"\n") {
			t.Errorf("--dry-run output doesn't list %s:\n%s", name, out)
		}
	}
}

// Naming the source file prunes the file generated from it, and a recursive
// path finds generated files in subdirectories.
func TestPruneAliasesResolvesPaths(t *testing.T) {
	root := writeModule(t, map[string]string{})
	t.Chdir(root)

	files, err := generatedFiles([]string{"users/users.go"})
	if err != nil || !slices.Equal(files, []string{filepath.Join("users", "users_iridium.go")}) {
		t.Errorf("users/users.go resolved to %v, %v", files, err)
	}
	files, err = generatedFiles([]string{"./..."})
	if err != nil || len(files) != 1 || !strings.HasSuffix(files[0], filepath.Join("users", "users_iridium.go")) {
		t.Errorf("./... resolved to %v, %v", files, err)
	}
	if _, err := executePruneAliases(t, "users/page.go"); err == nil {
		t.Error("pruning a file that wasn't generated succeeded")
	}
	if _, err := executePruneAliases(t, "users/users.go"); err != nil {
		t.Errorf("pruning by source file failed: %v", err)
	}
}

// A file that doesn't parse might use any helper, so nothing is pruned.
func TestPruneAliasesRefusesWhenAFileDoesNotParse(t *testing.T) {
	root := writeModule(t, map[string]string{
		"report/report.go": "package report\n\nfunc broken( {\n",
	})
	t.Chdir(root)

	if _, err := executePruneAliases(t, "users"); err == nil {
		t.Fatal("prune:aliases succeeded with a file that doesn't parse")
	}
	content, err := os.ReadFile(filepath.Join(root, "users/users_iridium.go"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != generatedUsers {
		t.Error("the generated file changed although the module couldn't be read")
	}
}

// prune:aliases on the alias generator's real output: a package keeps the
// display helpers it uses and the display import they need, a package using
// none loses them all with the import, and both still build.
func TestPruneAliasesOnGeneratedDisplayHelpers(t *testing.T) {
	dir := newAppModule(t)
	writeFile(t, filepath.Join(dir, "models", "venue.go"), `//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Venue
package models

import "github.com/iridiumgo/iridium/core/collections"

type Event struct{ Title string }

type Venue struct {
	ID     uint
	Name   string
	Status string
	Facts  []collections.Pair[string, string]
	Events []Event
}
`)
	writeFile(t, filepath.Join(dir, "models", "details.go"), `package models

import (
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/form"
)

// Details shows a venue with display fields.
func Details(d driver.IDriver[Venue]) *form.FormDefinitionResolvable[Venue] {
	return Form(d).Schema(
		DisplayText("Name").Copyable(),
		DisplayBadge("Status"),
		DisplayRepeater("Events").Schema(DisplayText("Title")),
	)
}
`)
	writeFile(t, filepath.Join(dir, "notes", "note.go"), `//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=Note
package notes

type Note struct {
	ID   uint
	Body string
}
`)
	writeFile(t, filepath.Join(dir, "notes", "edit.go"), `package notes

import (
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/form"
)

// Edit edits a note's body.
func Edit(d driver.IDriver[Note]) *form.FormDefinitionResolvable[Note] {
	return Form(d).Schema(FormInput("Body"))
}
`)
	runGo(t, dir, "generate", "./...")
	t.Chdir(dir)
	if out, err := executePruneAliases(t, "models", "notes"); err != nil {
		t.Fatalf("prune:aliases failed: %v\n%s", err, out)
	}

	const displayImport = "github.com/iridiumgo/iridium/core/field/display"
	displayHelpers := func(file string) []string {
		var names []string
		for _, name := range declaredNames(t, file) {
			if strings.HasPrefix(name, "Display") {
				names = append(names, name)
			}
		}
		return names
	}
	venue := filepath.Join(dir, "models", "venue_iridium.go")
	if got, want := displayHelpers(venue), []string{"DisplayBadge", "DisplayRepeater", "DisplayText"}; !slices.Equal(got, want) {
		t.Errorf("models kept display helpers %v, want %v", got, want)
	}
	if !slices.Contains(importPaths(t, venue), displayImport) {
		t.Errorf("models lost the display import its display helpers need: %v", importPaths(t, venue))
	}
	note := filepath.Join(dir, "notes", "note_iridium.go")
	if got := displayHelpers(note); len(got) != 0 {
		t.Errorf("notes uses no display field but kept %v", got)
	}
	if slices.Contains(importPaths(t, note), displayImport) {
		t.Error("notes kept the display import with no display helper left")
	}
	runGo(t, dir, "vet", "./...")
}
