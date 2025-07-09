package fields

import "iridium/core"

type Input struct {
	core.BaseField
	text string
}

func NewInput() *Input {
	return &Input{
		text: "Hello!",
	}
}

func (i *Input) Text(t string) *Input {
	i.text = t
	return i
}

// Override
func (i *Input) ColumnSpan(spans interface{}) *Input {
	i.BaseField.ColumnSpan(spans)
	return i
}

//func (i *Input) Render() templ.Component{
//    return InputComponent(i)
//}
