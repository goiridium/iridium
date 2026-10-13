package components

import "testing"

// A field concrete built on its own (NewInputConcrete("email"), as a custom
// view or standalone form might) set only its name, while it posts under its
// data path, which stayed empty: the field rendered name="" and its value was
// never sent. Its data path now starts as its name.
func TestStandaloneFieldConcretesPostUnderTheirName(t *testing.T) {
	for kind, form := range map[string]string{
		"input":  NewInputConcrete("email").GetFormName(),
		"select": NewSelectConcrete("country").GetFormName(),
		"switch": NewSwitchConcrete("active").GetFormName(),
	} {
		want := map[string]string{"input": "email", "select": "country", "switch": "active"}[kind]
		if form != want {
			t.Errorf("%s concrete posts under %q, want %q", kind, form, want)
		}
	}
	if got := NewInputConcrete("email").GetName(); got != "email" {
		t.Errorf("GetName() = %q, want email", got)
	}
}
