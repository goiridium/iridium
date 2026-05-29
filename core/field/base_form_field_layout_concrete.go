package field

type BaseFormFieldLayoutConcrete struct {
	BaseFormFieldConcrete
	GridColumnMap map[string]int
	Fields        []IField
	FieldsMap     map[string]IField
}

func NewBaseFormFieldLayoutConcrete(name string) *BaseFormFieldLayoutConcrete {
	return &BaseFormFieldLayoutConcrete{
		BaseFormFieldConcrete: *NewBaseFormFieldConcrete(name),
	}
}

// GetGridColumns returns the column map this layout subdivides its children
// into. Used to constrain (and resolve ColumnSpanFull on) the layout's direct
// children against the layout's own grid rather than the outer form's grid.
func (g *BaseFormFieldLayoutConcrete) GetGridColumns() map[string]int {
	return g.GridColumnMap
}

func (g *BaseFormFieldLayoutConcrete) GetFields() []IField {
	return g.Fields
}
func (g *BaseFormFieldLayoutConcrete) GetFieldMap() map[string]IField {
	return g.FieldsMap
}

func (g *BaseFormFieldLayoutConcrete) SetFields(fields []IField) {
	g.Fields = fields
}

func (g *BaseFormFieldLayoutConcrete) SetFieldMap(fieldsMap map[string]IField) {
	g.FieldsMap = fieldsMap
}
