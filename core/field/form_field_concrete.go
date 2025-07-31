package field

type BaseConcreteFormField struct {
	BaseConcreteField
	Live     bool
	Debounce string
}

func (bfc *BaseConcreteFormField) IsLive() bool {
	return bfc.Live
}

func (bfc *BaseConcreteFormField) GetDebounce() string {
	return bfc.Debounce
}
