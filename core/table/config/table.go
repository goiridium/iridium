package config

type ActiveFilterPosition string

const (
	// ActiveFilterPositionHeader places the active filters in the header section of the table.
	ActiveFilterHeader ActiveFilterPosition = "header"
	// ActiveFilterPositionAbove places the active filters above the table.
	ActiveFilterFooter ActiveFilterPosition = "footer"

	ActiveFilterHidden ActiveFilterPosition = "hidden"
)

func (afp ActiveFilterPosition) String() string {
	return string(afp)
}

type BulkActionsPosition string

const (
	// BulkActionsPositionHeader places the bulk actions in the header section of the table.
	BulkActionsHeader BulkActionsPosition = "header"
	// BulkActionsPositionAbove places the bulk actions above the table.
	BulkActionsFooter BulkActionsPosition = "footer"

	BulkActionsHidden BulkActionsPosition = "hidden"
)

func (bap BulkActionsPosition) String() string {
	return string(bap)
}
