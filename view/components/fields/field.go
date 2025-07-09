package fields

import "github.com/a-h/templ"

type Field interface {
	Render() templ.Component
}
