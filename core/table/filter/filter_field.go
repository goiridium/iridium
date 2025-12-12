package filter

type FilterField struct {
	Id                string
	Name              string
	Value             []string
	Required          bool
	ReadOnlyBool      bool
	ValidationMessage string
}

func (ff *FilterField) GetId() string {
	return ff.Id
}

func (ff *FilterField) GetName() string {
	return ff.Name
}

func (ff *FilterField) GetValue() []string {
	return ff.Value
}

func (ff *FilterField) IsRequired() bool {
	return ff.Required
}

func (ff *FilterField) GetSingleValue() string {
	if len(ff.Value) == 0 {
		return ""
	}
	return ff.Value[0]
}

func (ff *FilterField) IsReadOnly() bool {
	return ff.ReadOnlyBool
}

func (ff *FilterField) GetValidationMessage() string {
	return ff.ValidationMessage
}
