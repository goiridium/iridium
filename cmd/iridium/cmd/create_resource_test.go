package cmd

import (
	"io"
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
