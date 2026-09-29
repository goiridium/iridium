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
