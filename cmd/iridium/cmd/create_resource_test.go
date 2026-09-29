package cmd

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

// executeMakeResource runs make:resource through cobra, as the CLI does, so
// argument checks apply. A panic fails the test instead of the binary.
func executeMakeResource(t *testing.T, args ...string) (err error) {
	t.Helper()
	t.Cleanup(func() {
		if err := CreateResourceCmd.Flags().Set("force", "false"); err != nil {
			t.Error(err)
		}
	})
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("make:resource %v panicked: %v", args, r)
		}
	}()
	CreateResourceCmd.SetArgs(args)
	CreateResourceCmd.SetOut(io.Discard)
	CreateResourceCmd.SetErr(io.Discard)
	return CreateResourceCmd.Execute()
}

func TestMakeResourceWithoutArgumentsIsAUsageError(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := executeMakeResource(t); err == nil {
		t.Fatal("make:resource without a model name succeeded")
	}
}

// The resource name becomes a directory under ./iridium/resources and a Go
// package name, so it can't climb out of that directory or break the package
// clause; neither can the model name it defaults from.
func TestMakeResourceRefusesNamesThatAreNotPackageNames(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "app")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	for _, args := range [][]string{
		{"User", "models/user.go", "../../../escaped"},
		{"User", "models/user.go", "../../escaped"},
		{"User", "models/user.go", "nested/name"},
		{"User", "models/user.go", "Blog-Post"},
		{"User", "models/user.go", ""},
		{"../../../Escaped"},
		{"user"},
	} {
		if err := executeMakeResource(t, args...); err == nil {
			t.Errorf("make:resource %q succeeded", args)
		}
	}
	for _, path := range []string{
		filepath.Join(root, "escaped_resource"),
		filepath.Join(dir, "escaped_resource"),
		filepath.Join(dir, "iridium", "resources", "nested"),
		filepath.Join(dir, "iridium", "resources", "Blog-Post_resource"),
		filepath.Join(dir, "iridium", "resources", "_resource"),
		filepath.Join(dir, "iridium", "resources", "user_resource"),
	} {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("make:resource wrote %s", path)
		}
	}
}

// userModel is the model file the make:resource tests generate a resource for.
const userModel = `package models

type User struct {
	ID    uint
	Name  string
	Email string
}
`

// Running make:resource again for the same model must not wipe the files the
// first run wrote, which the developer has usually edited since.
func TestMakeResourceDoesNotOverwriteWithoutForce(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.0\n")
	writeFile(t, filepath.Join(dir, "models", "user.go"), userModel)
	if err := executeMakeResource(t, "User"); err != nil {
		t.Fatal(err)
	}
	edited := filepath.Join(dir, "iridium", "resources", "user_resource", "resource.go")
	original, err := os.ReadFile(edited)
	if err != nil {
		t.Fatal(err)
	}
	handEdit := string(original) + "\n// A field added by hand.\n"
	writeFile(t, edited, handEdit)

	if err := executeMakeResource(t, "User"); err == nil {
		t.Error("a second make:resource for the same model succeeded without --force")
	}
	if got, _ := os.ReadFile(edited); string(got) != handEdit {
		t.Fatal("a second make:resource overwrote the hand-edited resource.go")
	}

	if err := executeMakeResource(t, "User", "--force"); err != nil {
		t.Fatalf("make:resource --force: %v", err)
	}
	if got, _ := os.ReadFile(edited); string(got) != string(original) {
		t.Fatal("make:resource --force did not rewrite resource.go")
	}
}
