package components

type ImageColumnInstance struct {
	ImageColumnConcrete
	ValueStr string
}

func NewImageColumnInstance(value string, columnDef *ImageColumnConcrete) *ImageColumnInstance {
	return &ImageColumnInstance{
		ImageColumnConcrete: *columnDef,
		ValueStr:            value,
	}
}

func (i *ImageColumnInstance) GetImagePath() string {
	if i.PathStr == "" {
		return i.ValueStr
	}
	return i.PathStr
}
