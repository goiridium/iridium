package app

import (
	"fmt"
	"iridium/core/driver/drivers"
	"iridium/core/form"
	"iridium/core/resource"
	"iridium/core/rules"
	"iridium/core/table"
	"iridium/view/components/columns"
	"iridium/view/components/fields"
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
		SetTable(*table.NewTable[Appointment]("/admin/appointments").SetColumns(
			columns.NewTextColumn[Appointment]("ID").SetSearchable(true).SetSortable(true),
			columns.NewTextColumn[Appointment]("Name"),
		)).
		SetForm(*form.NewForm[Appointment]().SetFields(
			fields.NewFormInput[Appointment]("ID"),
			fields.NewFormInput[Appointment]("Name").SetRules(rules.In[Appointment]([]string{"Larry"})),
			fields.NewFormInput[Appointment]("City"),
			fields.NewFormInput[Appointment]("Location"),
		))
	r.SetPages(*r.NewViewPage(), *r.NewCreatePage(), *r.NewEditPage())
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
