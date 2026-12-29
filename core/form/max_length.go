package form

import (
	"fmt"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/network/wrapper"
)

// checkMaxLengths panics for a field whose MaxLength allows more than a form of
// the app that serves mux holds of one value, since a text it allows would be
// refused. The limit counts bytes, so a text of fewer characters may be too.
func checkMaxLengths(nodes []*field.FieldNode, mux wrapper.IMux) {
	refuseLongerThan(config.From(wrapper.ContextOf(mux)).FormStateLimits.StringBytes(), nodes)
}

func refuseLongerThan(limit int, nodes []*field.FieldNode) {
	for _, node := range nodes {
		if node.MaxLength() > limit {
			panic(fmt.Sprintf(
				"form field %q has MaxLength(%d), but a form holds at most %d bytes of one value, so a text that long would be refused. "+
					"Lower its MaxLength, or raise FormStateLimits.MaxStringBytes in the app's config.",
				node.Name, node.MaxLength(), limit,
			))
		}
		refuseLongerThan(limit, node.Children())
	}
}
