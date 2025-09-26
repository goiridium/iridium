package app

import (
	"fmt"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/resource"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/view/components/columns"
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
				columns.NewTextColumn[Appointment]("ID").Searchable().Sortable(),
				columns.NewTextColumn[Appointment]("NameStr"),
			),
		)
	// Form(*form.NewForm[Appointment]().SchemaArr(
	//	components.NewFormInput[Appointment]("ID"),
	//	components.NewFormInput[Appointment]("NameStr").Rules(rules.In[Appointment]([]string{"Larry"})),
	//	components.NewFormInput[Appointment]("City"),
	//	components.NewFormInput[Appointment]("Location"),
	// ))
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
