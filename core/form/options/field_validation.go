package options

import "slices"

const (
	CustomList = iota
	IgnoreAll
	IncludeAll
)

type FieldValidation struct {
	Fields []string
	State  int
}

func NewCustomFieldValidation(fields ...string) *FieldValidation {
	return &FieldValidation{
		Fields: fields,
		State:  CustomList,
	}
}

func NewIgnoreAllFieldValidation() *FieldValidation {
	return &FieldValidation{
		Fields: nil,
		State:  IgnoreAll,
	}
}

func NewIncludeAllFieldValidation() *FieldValidation {
	return &FieldValidation{
		Fields: nil,
		State:  IncludeAll,
	}
}

func (fv *FieldValidation) RequiresValidation(fullPath string) bool {
	if fv.State == IgnoreAll {
		return false
	}
	if fv.State == IncludeAll {
		return true
	}
	if slices.Contains(fv.Fields, fullPath) {
		return true
	}
	return false
}
