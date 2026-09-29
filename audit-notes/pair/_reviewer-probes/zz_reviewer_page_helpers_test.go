package example

import "testing"

// Reviewer probe: the generated page helpers configure the form they are
// given. One form shared by View and Edit pages (the helpers take a form, so
// passing the same one is natural) ends up disabled and in one operation.
func TestReviewerPageHelpersMutateTheSharedForm(t *testing.T) {
	f := Form()
	t.Logf("fresh form: disabled %v, operation %q", f.DisabledBool.StaticValue, f.OperationStr.StaticValue)
	_ = EditPage(f)
	t.Logf("after EditPage(f): disabled %v, operation %q", f.DisabledBool.StaticValue, f.OperationStr.StaticValue)
	_ = ViewPage(f)
	t.Logf("after ViewPage(f): disabled %v, operation %q (the edit page's form)", f.DisabledBool.StaticValue, f.OperationStr.StaticValue)
	if f.DisabledBool.StaticValue {
		t.Error("the edit page's form is now disabled and in the view operation: the helpers changed the shared definition")
	}
}
