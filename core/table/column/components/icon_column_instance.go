package components

type IconColumnInstance struct {
	IconColumnConcrete
	ValueStr string
}

func NewIconColumnInstance(value string, columnDef *IconColumnConcrete) *IconColumnInstance {
	return &IconColumnInstance{
		IconColumnConcrete: *columnDef,
		ValueStr:           value,
	}
}
