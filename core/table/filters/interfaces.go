package filters

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
)

type ITableFilter[T core.Model] interface {
	ITableFilterView
}

// ITableFilterView is what a table's views read of a filter: the same for
// every model.
type ITableFilterView interface {
	GetKey() string
	IsPinned() bool
	IsAboveTable() bool
	IsInFilterModal() bool
	IsHiddenFromActiveFilters() bool
	IsHidden() bool
	Component() templ.Component
}

// IFilterLabels is an optional capability implemented by option-based filters
// (select, tab, and a switch's on and off). It maps each stored filter value to
// the human-readable label the user actually picked, so the "Active Filters"
// bar can show the label (e.g. "Goodbye") instead of the raw stored key (e.g.
// "2"). Filters that don't implement it simply fall back to displaying the raw
// value.
type IFilterLabels interface {
	// GetValueLabels returns a value->label map for this filter's options.
	GetValueLabels() map[string]string
}

// IClockFilter is an optional capability of time filters: ShowsAMPM reports
// whether the filter's box shows its time as 2:30 PM. The value has it as
// 14:30 all the same, so the "Active Filters" bar writes it as the box does.
type IClockFilter interface {
	ShowsAMPM() bool
}

// IOfferedValues is an optional capability of option-based filters (select,
// tab): Offers reports whether value is one of the options the filter offers
// this request. A requested value it doesn't offer never reaches the driver.
type IOfferedValues interface {
	Offers(value string) bool
}

// INormalizedValues is an optional capability of filters a person types a
// value into (text): NormalizeValue returns the value the driver gets for one
// a request sent. A value it makes empty never reaches the driver.
type INormalizedValues interface {
	NormalizeValue(value string) string
}

// IRequiredFilter is an optional capability for "non-dismissable" filters: ones
// the user must always have applied (e.g. a tab filter with a default that
// should never be cleared away to an unfiltered state). When the user tries to
// clear such a filter the table re-applies GetRequiredDefault() instead of
// removing it, and the active-filter chip hides its dismiss (X) control.
type IRequiredFilter interface {
	// IsFilterRequired reports whether this filter must always have a value.
	IsFilterRequired() bool
	// GetRequiredDefault is the value the table falls back to when a required
	// filter would otherwise be cleared.
	GetRequiredDefault() string
}

// ITableFilterResolvable is implemented by every filter's resolvable form. A
// table holds resolvables and resolves each into a concrete ITableFilter per
// request (see TableDefinition.ResolveFilters), so filter properties — labels,
// options, visibility, defaults — can be driven by per-request callbacks.
type ITableFilterResolvable[T core.Model] interface {
	GetKey() string
	Resolve(ctx *ctxdriver.Column) ITableFilter[T]
}
