package app

import (
	"fmt"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/resource"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/view/components/columns"
)

type AppointmentResource resource.Resource[Appointment]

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
		SetDriver(arrayDriver).
		SetIcon("calendar").
		SetTable(*table.NewTable[Appointment]("appointments").SetColumns(
			columns.NewTextColumn[Appointment]("ID").SetSearchable(true).SetSortable(true),
			columns.NewTextColumn[Appointment]("Name"),
		)).
		SetForm(*form.NewForm[Appointment]().SetFields(
			components.NewFormInput[Appointment]("ID"),
			components.NewFormInput[Appointment]("Name").SetRules(rules.In[Appointment]([]string{"Larry"})),
			components.NewFormInput[Appointment]("City"),
			components.NewFormInput[Appointment]("Location"),
		))
	//r.SetPages(r.NewListPage(), r.NewViewPage(), r.NewCreatePage(), r.NewEditPage())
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
