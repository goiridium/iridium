package fieldset

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
)

type TextConcrete struct {
	PrefixIconObj  *icon.Icon
	TextStr        string
	PostfixIconObj *icon.Icon
}

func (tc *TextConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TextFieldSet, tc)
}
