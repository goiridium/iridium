package actions

type ActionConcrete struct {
	NameStr      string
	TextStr      string
	AttributeMap map[string]any
}

func (ac *ActionConcrete) GetName() string {
	return ac.NameStr
}
