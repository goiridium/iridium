package traits

import (
	"strings"

	"github.com/iridiumgo/iridium/network/wrapper"
)

type action struct {
	routeSegments         []string
	actionRegisterMethods func(prefix string, mux wrapper.IMux)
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
	for i := range carrier.actions {
		// Prepend the prefix to the beginning of route segments
		carrier.actions[i].routeSegments = append([]string{prefix}, carrier.actions[i].routeSegments...)
	}
	c.actions = append(c.actions, carrier.actions...)
	return c
}

func (c *Actionable) SubActionable(carrier *Actionable) *Actionable {
	return c.PrefixedSubActionable("", carrier)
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

// ClearActions will remove all registered actions apart of Actionable
func (c *Actionable) ClearActions() {
	c.actions = make([]action, 0)
}

// Execute executes all actions. This happens once all route prefixes are set.
func (c *Actionable) Execute(mux wrapper.IMux) {
	for _, a := range c.actions {
		for i, prefix := range a.routeSegments {
			if prefix == "" {
				continue
			}
			if prefix[0] != '/' {
				prefix = "/" + prefix
			}
			if prefix[len(prefix)-1] == '/' {
				prefix = prefix[:len(prefix)-1]
			}
			a.routeSegments[i] = prefix
		}
		route := strings.Join(a.routeSegments, "")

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
		}
	}

	return copyA
}
