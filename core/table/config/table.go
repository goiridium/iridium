package config

type ActiveFilterPosition string

const (
	// ActiveFilterHeader places the active filters in the header section of the table.
	ActiveFilterHeader ActiveFilterPosition = "header"
	// ActiveFilterFooter places the active filters above the table.
	ActiveFilterFooter ActiveFilterPosition = "footer"
	// ActiveFilterHidden hides the active filters on the table
	ActiveFilterHidden ActiveFilterPosition = "hidden"
)

func (afp ActiveFilterPosition) String() string {
	return string(afp)
}

type BulkActionsPosition string

const (
	// BulkActionsHeader places the bulk actions in the header section of the table.
	BulkActionsHeader BulkActionsPosition = "header"
	// BulkActionsFooter places the bulk actions above the table.
	BulkActionsFooter BulkActionsPosition = "footer"
	// BulkActionsHidden hides the bulk actions apart of the table.
	BulkActionsHidden BulkActionsPosition = "hidden"
)

func (bap BulkActionsPosition) String() string {
	return string(bap)
}

type GroupedActionsPosition string

const (
	// GroupedActionsRight places grouped row actions in the right-side actions column.
	GroupedActionsRight GroupedActionsPosition = "right"
	// GroupedActionsLeft places grouped row actions next to the row selection column.
	GroupedActionsLeft GroupedActionsPosition = "left"
)

func (gap GroupedActionsPosition) String() string {
	return string(gap)
}

type PaginationStyle string

const (
	PaginationStyleSimple PaginationStyle = "simple"
	PaginationStyleFull   PaginationStyle = "full"
	PaginationStyleNone   PaginationStyle = "none"
)

func (ps PaginationStyle) String() string {
	return string(ps)
}

type TableDensity string

const (
	TableDensityDefault TableDensity = ""
	TableDensityCompact TableDensity = "compact"
	TableDensityMini    TableDensity = "mini"
)

func (td TableDensity) String() string {
	return string(td)
}
