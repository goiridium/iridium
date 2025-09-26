package fieldset

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type TextConcrete struct {
	PrefixIconObj  *icon.Icon
	TextStr        string
	PostfixIconObj *icon.Icon
}

func (tc *TextConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TextFieldSet, tc)
}
