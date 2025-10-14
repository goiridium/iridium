package traits

import (
	"fmt"
	"strings"
)

type Actionable struct {
	prefixes              []string
	actionRegisterMethods []func(prefix string)
}

func NewCarrier(prefix string) *Actionable {
	return &Actionable{
		prefixes:              []string{prefix},
		actionRegisterMethods: make([]func(prefix string), 0),
	}
}

func (c *Actionable) SubCarrier(carrier *Actionable) *Actionable {
	c.prefixes = append(c.prefixes, carrier.prefixes...)
	c.actionRegisterMethods = append(c.actionRegisterMethods, carrier.actionRegisterMethods...)
	return c
}

func (c *Actionable) Register(fn func(prefix string)) {
	c.actionRegisterMethods = append(c.actionRegisterMethods, fn)
}

func (c *Actionable) ReplaceCurrentPrefix(prefix string) {
	c.prefixes[0] = prefix
}

func (c *Actionable) Execute() {
	for _, prefix := range c.prefixes {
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
	urlPrefix := strings.Join(c.prefixes, "")
	fmt.Println("EXECUTING!!!")
	fmt.Println(len(c.actionRegisterMethods))

	for _, method := range c.actionRegisterMethods {
		method(urlPrefix)
	}
}
