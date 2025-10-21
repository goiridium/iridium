package traits

import (
	"strings"
)

type action struct {
	routeSegments         []string
	actionRegisterMethods func(prefix string)
}

// Actionable is a trait that allows for registering actions.
// It requires the actions to provide a registration method which is provided
// a route before being called. That route is constructed as the action bubbles
// up, for example from row_action -> table -> table_page -> panel.
// Once the route is constructed, the action is called.
type Actionable struct {
	actions []action
}

func NewCarrier() *Actionable {
	return &Actionable{}
}

// SubActionable accepts a sub Actionable struct and appends the prefix to the
// route segments of the sub Actionable.
func (c *Actionable) SubActionable(prefix string, carrier *Actionable) *Actionable {
	for i := range carrier.actions {
		// Prepend the prefix to the beginning of route segments
		carrier.actions[i].routeSegments = append([]string{prefix}, carrier.actions[i].routeSegments...)
	}
	c.actions = append(c.actions, carrier.actions...)
	return c
}

// Register accepts a name for the action and function.
// The function contains the call to the bootstrapper to register the action
// with the router once a final and full route is constructed and provided.
func (c *Actionable) Register(name string, fn func(route string)) {
	c.actions = append(
		c.actions, action{
			routeSegments:         []string{name},
			actionRegisterMethods: fn,
		},
	)
}

// Execute executes all actions. This happens once all route prefixes are set.
func (c *Actionable) Execute() {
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

		a.actionRegisterMethods(route)
	}
}
