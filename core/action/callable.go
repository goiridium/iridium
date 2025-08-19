package action

// Callable is the true concrete version of a resolvable action. I've separated it out for rendering purposes to not pollute
// the action view struct with context (or the callback function it has no need of)

type CallableAction[Context any] struct {
	action      ConcreteAction
	HandlerFunc func(ctx *Context)
}
