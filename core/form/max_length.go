package form

import (
	"fmt"

	"github.com/goiridium/iridium/core/field"
)

// refuseLongerThan panics for a field whose MaxLength allows more than limit,
// the bytes a form of the app takes of one value, since a text it allows would
// be refused. The limit counts bytes, so a text of fewer characters may be too.
func refuseLongerThan(limit int, nodes []*field.FieldNode) {
	for _, node := range nodes {
		if node.MaxLength() > limit {
			panic(fmt.Sprintf(
				"form field %q has MaxLength(%d), but a form takes at most %d bytes of one value, so a text that long would be refused. "+
					"Lower its MaxLength, or raise FormStateLimits.MaxStringBytes in the app's config.",
				node.Name, node.MaxLength(), limit,
			))
		}
		refuseLongerThan(limit, node.Children())
	}
}
