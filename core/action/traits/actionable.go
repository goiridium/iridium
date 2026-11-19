package traits

import (
	"strings"

	"github.com/goiridium/iridium/network/wrapper"
)

type action struct {
	routeSegments         []string
	actionRegisterMethods func(prefix string, mux wrapper.IMux)
	// source names the builder call that added the action, so a later call
	// of the same builder can remove it (see RemoveSource).
	source string
}

// Actionable is a trait that allows for registering actions.
// It requires the actions to provide a registration method which is provided
// a route before being called. That route is constructed as the action bubbles
// up, for example from row_action -> table -> table_page -> panel.
// Once the route is constructed, the action is called.
type Actionable struct {
	actions []action
}

func NewActionable() *Actionable {
	return &Actionable{}
}

// PrefixedSubActionable accepts a sub Actionable struct and appends the prefix to the
// route segments of the sub Actionable.
func (c *Actionable) PrefixedSubActionable(prefix string, carrier *Actionable) *Actionable {
	if c == nil || carrier == nil {
		return c
	}

	for _, carrierAction := range carrier.actions {
		// Copy the route before prefixing it. A carrier can be registered under
		// more than one parent, and composing it must not rewrite the carrier's
		// own route tree.
		routeSegments := make([]string, 1, len(carrierAction.routeSegments)+1)
		routeSegments[0] = prefix
		routeSegments = append(routeSegments, carrierAction.routeSegments...)
		c.actions = append(c.actions, action{
			routeSegments:         routeSegments,
			actionRegisterMethods: carrierAction.actionRegisterMethods,
			source:                carrierAction.source,
		})
	}
	return c
}

func (c *Actionable) SubActionable(carrier *Actionable) *Actionable {
	return c.PrefixedSubActionable("", carrier)
}

// PrefixedSubActionableFrom is PrefixedSubActionable for a builder that
// replaces a set of actions: the copied actions are marked with source, so
// the builder's next call can remove them with RemoveSource.
func (c *Actionable) PrefixedSubActionableFrom(source, prefix string, carrier *Actionable) *Actionable {
	if c == nil || carrier == nil {
		return c
	}
	from := len(c.actions)
	c.PrefixedSubActionable(prefix, carrier)
	for i := from; i < len(c.actions); i++ {
		c.actions[i].source = source
	}
	return c
}

// RemoveSource removes the actions an earlier PrefixedSubActionableFrom call
// with source added. A builder that replaces its set of actions calls it
// first, so an action it no longer holds has no route left.
func (c *Actionable) RemoveSource(source string) {
	if c == nil || source == "" {
		return
	}
	kept := c.actions[:0]
	for _, a := range c.actions {
		if a.source != source {
			kept = append(kept, a)
		}
	}
	c.actions = kept
}

// Prefix prepends a segment to every action's route segments on THIS Actionable
// in place, without copying the actions onto another carrier. Use this to nest a
// carrier's routes under a parent path when the carrier still registers its own
// routes via Execute — PrefixedSubActionable would additionally append the
// actions onto the parent and cause a double registration.
func (c *Actionable) Prefix(prefix string) *Actionable {
	for i := range c.actions {
		c.actions[i].routeSegments = append([]string{prefix}, c.actions[i].routeSegments...)
	}
	return c
}

// Register accepts a name for the action and function.
// The function contains the call to the bootstrapper to register the action
// with the router once a final and full route is constructed and provided.
func (c *Actionable) Register(name string, fn func(route string, mux wrapper.IMux)) {
	c.actions = append(
		c.actions, action{
			routeSegments:         []string{name},
			actionRegisterMethods: fn,
		},
	)
}

// RegisterFrom is Register for a builder whose route a copy of its owner
// must take over: the action is marked with source, so Rebind can point it
// at the copy.
func (c *Actionable) RegisterFrom(source, name string, fn func(route string, mux wrapper.IMux)) {
	c.Register(name, fn)
	c.actions[len(c.actions)-1].source = source
}

// Rebind replaces the registration function of the actions marked with
// source, keeping their routes and order. A copied owner uses it so the
// routes it carries run against the copy, not the original.
func (c *Actionable) Rebind(source string, fn func(route string, mux wrapper.IMux)) {
	if c == nil || source == "" {
		return
	}
	for i := range c.actions {
		if c.actions[i].source == source {
			c.actions[i].actionRegisterMethods = fn
		}
	}
}

// ClearActions will remove all registered actions apart of Actionable
func (c *Actionable) ClearActions() {
	c.actions = make([]action, 0)
}

// Execute executes all actions. This happens once all route prefixes are set.
func (c *Actionable) Execute(mux wrapper.IMux) {
	if c == nil {
		return
	}

	for _, a := range c.actions {
		routeSegments := make([]string, len(a.routeSegments))
		for i, prefix := range a.routeSegments {
			if prefix == "" {
				routeSegments[i] = prefix
				continue
			}
			if prefix[0] != '/' {
				prefix = "/" + prefix
			}
			if prefix[len(prefix)-1] == '/' {
				prefix = prefix[:len(prefix)-1]
			}
			routeSegments[i] = prefix
		}
		route := strings.Join(routeSegments, "")

		a.actionRegisterMethods(route, mux)
	}
}

// Deepcopy creates a copy of the Actionable struct
// We need this to allow routes to navigate through our registration process in different ways
// For example, an action on a view page should be re-registered on the edit and create pages.
func (c *Actionable) DeepCopy() *Actionable {
	if c == nil {
		return nil
	}

	copyA := &Actionable{
		actions: make([]action, len(c.actions)),
	}

	for i, a := range c.actions {
		// Deep copy routeSegments slice
		segmentsCopy := make([]string, len(a.routeSegments))
		copy(segmentsCopy, a.routeSegments)

		copyA.actions[i] = action{
			routeSegments:         segmentsCopy,
			actionRegisterMethods: a.actionRegisterMethods, // functions are immutable references
			source:                a.source,
		}
	}

	return copyA
}
