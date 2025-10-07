package app

import (
	"fmt"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/app/models"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/resource"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/table"
	components2 "github.com/iridiumgo/iridium/core/table/column/components"
)

type AppointmentResource resource.IResource[Appointment]

type Appointment struct {
	ID         int
	Name       string
	City       string
	Location   string
	Valid      bool
	Attendance int
}

func NewAppointmentResource() AppointmentResource {
	appointments := GenerateMockAppointments()
	arrayDriver := drivers.NewArrayDriver[Appointment](appointments)
	r := resource.NewResource[Appointment]("Appointments").
		Driver(arrayDriver).
		Icon(icons.Calendar).
		Table(
			*table.NewTable[Appointment]("appointments").Columns(
				components2.NewTextColumnResolvable[models.User]("ID").
					Sortable().
					Searchable().
					ArraySortQuery(
						func(items []models.User, ctx *context.ColumnSortQueryContext) []models.User {
							logger.Debug("In here!")
							return items[:10]
						},
					),
				components2.NewTextColumnResolvable[models.User]("Name").
					Searchable().GormSearchQuery(
					func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {

					},
				),
			),
		).
		Form(
			*form.NewForm[Appointment]().
				Driver(arrayDriver).
				Schema(
					components.NewInputResolvable[Appointment]("ID"),
					components.NewInputResolvable[Appointment]("NameStr").Rules(rules.In[Appointment]([]string{"Larry"})),
					components.NewInputResolvable[Appointment]("City"),
					components.NewInputResolvable[Appointment]("Location"),
				),
		)
	r.Pages(r.NewListPage(), r.NewViewPage(), r.NewCreatePage(), r.NewEditPage())
	return r
}

func GenerateMockAppointments() []Appointment {
	appointments := make([]Appointment, 0)

	for i := 1; i <= 100_000; i++ {
		appt := Appointment{
			ID:         i,
			Name:       fmt.Sprintf("Appointment %d", i),
			City:       "Cityville",
			Location:   fmt.Sprintf("Room %d", i),
			Valid:      i%2 == 0,
			Attendance: i * 5,
		}
		appointments = append(appointments, appt)
	}

	return appointments
}
