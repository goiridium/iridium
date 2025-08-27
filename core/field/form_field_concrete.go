package field

type BaseConcreteFormField struct {
	BaseConcreteField
	CLive     bool
	CDebounce string
}

func NewBaseConcreteFormField(name string) *BaseConcreteFormField {
	return &BaseConcreteFormField{
		BaseConcreteField: *NewBaseConcreteField(name),
		CDebounce:         "500",
	}
}

func (bfc *BaseConcreteFormField) IsLive() bool {
	return bfc.CLive
}

func (bfc *BaseConcreteFormField) GetDebounce() string {
	return bfc.CDebounce
}
