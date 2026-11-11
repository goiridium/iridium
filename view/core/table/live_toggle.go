package table

import (
	"github.com/a-h/templ"
	coretable "github.com/goiridium/iridium/core/table"
)

// footer is the paginated footer to render. When a live table has no top bar
// or title header for its pause toggle, the toggle opens the footer, ahead of
// the app's own footer-start hooks.
func (c *Table) footer() *coretable.TableFooterConcrete {
	footer := c.TableFooter
	if !c.LiveToggleInFooter() {
		return &footer
	}
	hooks := make(map[coretable.TableViewHook][]templ.Component, len(footer.ViewHooks)+1)
	for hook, components := range footer.ViewHooks {
		hooks[hook] = components
	}
	hooks[coretable.HookFooterStart] = append([]templ.Component{c.LiveToggle()}, footer.ViewHooks[coretable.HookFooterStart]...)
	footer.ViewHooks = hooks
	return &footer
}
