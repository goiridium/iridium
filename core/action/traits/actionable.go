package traits

import (
	"strings"
)

type action struct {
	prefixes              []string
	actionRegisterMethods func(prefix string)
}

type Actionable struct {
	actions []action
}

func NewCarrier() *Actionable {
	return &Actionable{}
}

func (c *Actionable) SubCarrier(prefix string, carrier *Actionable) *Actionable {
	for _, a := range carrier.actions {
		a.prefixes = append(a.prefixes, prefix)
	}
	c.actions = append(c.actions, carrier.actions...)
	return c
}

func (c *Actionable) Register(name string, fn func(prefix string)) {
	c.actions = append(
		c.actions, action{
			prefixes:              []string{name},
			actionRegisterMethods: fn,
		},
	)
}

func (c *Actionable) Execute() {
	for _, a := range c.actions {
		for _, prefix := range a.prefixes {
			if prefix == "" {
				continue
			}
			if prefix[0] != '/' {
				prefix = "/" + prefix
			}
			if prefix[len(prefix)-1] == '/' {
				prefix = prefix[:len(prefix)-1]
			}
		}
		urlPrefix := strings.Join(a.prefixes, "")

		a.actionRegisterMethods(urlPrefix)
	}
}
