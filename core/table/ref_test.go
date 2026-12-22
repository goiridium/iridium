package table_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
)

type refLine struct{ Name string }

type refCustomer struct{ Name string }

type refOrder struct {
	ID       uint
	Name     string
	Customer *refCustomer
	Lines    []refLine
}

func (o refOrder) GetID() uint { return o.ID }

// A ref on another type than the table's, a repeater row's say, named
// whichever field of the table's model has the same name: a "line name"
// column listed the orders' names.
func TestATablesColumnsFiltersAndSortRefuseAnotherTypesRef(t *testing.T) {
	line := ref.Of(func(l *refLine) *string { return &l.Name })
	for what, build := range map[string]func(){
		"text column":   func() { columns.NewText[refOrder](line) },
		"badge column":  func() { columns.NewBadge[refOrder](line) },
		"icon column":   func() { columns.NewIcon[refOrder](line) },
		"image column":  func() { columns.NewImage[refOrder](line) },
		"select column": func() { columns.NewSelect[refOrder](line) },
		"custom column": func() { columns.NewCustom[refOrder](line) },
		"text filter":   func() { filters.NewText[refOrder](line) },
		"select filter": func() { filters.NewSelect[refOrder](line) },
		"switch filter": func() { filters.NewSwitch[refOrder](line) },
		"tab filter":    func() { filters.NewTab[refOrder](line) },
		"time filter":   func() { filters.NewTime[refOrder](line) },
		"default sort":  func() { new(table.TableDefinition[refOrder]).DefaultSort(line, driver.Ascending) },
	} {
		t.Run(what, func(t *testing.T) {
			defer func() {
				message := fmt.Sprint(recover())
				for _, want := range []string{`"Name"`, "table_test.refLine", "table_test.refOrder"} {
					if !strings.Contains(message, want) {
						t.Errorf("panicked with %q, want it to name %s", message, want)
					}
				}
			}()
			build()
		})
	}

	// The table's own refs, through a relation too, and strings still name them.
	columns.NewText[refOrder](ref.Of(func(o *refOrder) *string { return &o.Name }))
	columns.NewText[refOrder](ref.Of(func(o *refOrder) *string { return &o.Customer.Name }))
	columns.NewText[refOrder]("Lines")
}
