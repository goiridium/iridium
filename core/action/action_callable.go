package action

import "net/http"

// Callable is the true concrete version of a resolvable action. I've separated it out for rendering purposes to not pollute
// the action view struct with context (or the callback function it has no need of)

type ActionCallable struct {
	action           ActionConcrete
	RegisterFunction func(w http.ResponseWriter, r *http.Request)
}
