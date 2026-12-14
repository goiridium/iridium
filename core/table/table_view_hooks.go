package table

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/tools"
)

type TableViewHook string

const (
	HookBeforeTable         TableViewHook = "before-table"
	HookAfterTable          TableViewHook = "after-table"
	HookTitleLeft           TableViewHook = "title-left"
	HookTitleCentre         TableViewHook = "title-centre"
	HookTitleRight          TableViewHook = "title-right"
	HookToolbarStart        TableViewHook = "toolbar-start"
	HookToolbarEnd          TableViewHook = "toolbar-end"
	HookHeaderActionsBefore TableViewHook = "header-actions-before"
	HookHeaderActionsAfter  TableViewHook = "header-actions-after"
	HookBeforeContent       TableViewHook = "before-content"
	HookAfterContent        TableViewHook = "after-content"
	HookFooterStart         TableViewHook = "footer-start"
	HookFooterCentre        TableViewHook = "footer-centre"
	HookFooterEnd           TableViewHook = "footer-end"
)

type tableViewHookResolvable tools.Resolvable[*ctxdriver.Column, templ.Component]

func (rt *TableDefinition[T]) ViewHook(position TableViewHook, component templ.Component) *TableDefinition[T] {
	return rt.addViewHook(position, tableViewHookResolvable{StaticValue: component, IsStatic: true})
}

func (rt *TableDefinition[T]) ViewHookFn(position TableViewHook, fn func(ctx *ctxdriver.Column) (templ.Component, error)) *TableDefinition[T] {
	var hook tools.Resolvable[*ctxdriver.Column, templ.Component]
	tools.SetFieldCallback(&hook, "ViewHookFn", fn)
	return rt.addViewHook(position, tableViewHookResolvable(hook))
}

func (rt *TableDefinition[T]) addViewHook(position TableViewHook, hook tableViewHookResolvable) *TableDefinition[T] {
	if rt.ViewHooksMap == nil {
		rt.ViewHooksMap = make(map[TableViewHook][]tableViewHookResolvable)
	}
	rt.ViewHooksMap[position] = append(rt.ViewHooksMap[position], hook)
	return rt
}

func (rt *TableDefinition[T]) resolveViewHooks(ctx *ctxdriver.Column) map[TableViewHook][]templ.Component {
	resolved := make(map[TableViewHook][]templ.Component, len(rt.ViewHooksMap))
	for position, hooks := range rt.ViewHooksMap {
		for _, hook := range hooks {
			component := (*tools.Resolvable[*ctxdriver.Column, templ.Component])(&hook).Get(ctx)
			if component != nil {
				resolved[position] = append(resolved[position], component)
			}
		}
	}
	return resolved
}
