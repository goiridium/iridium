package widgets

import (
	"github.com/asosick/iridium/core/widget/resolvable"
)

type TableWidget[T any] struct {
	Table resolvable.TableWidgetInstance[T]
}
