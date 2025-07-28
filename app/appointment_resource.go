package app

import (
	"fmt"
	"iridium/core/driver/drivers"
	"iridium/core/form"
	"iridium/core/resource"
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
		SetIcon("appointment").
		SetTable(*table.NewTable[Appointment](
			columns.NewTextColumn[Appointment]("ID"),
			columns.NewTextColumn[Appointment]("Name"),
		)).
		SetForm(*form.NewForm[Appointment]().SetFields(
			fields.NewFormInput[Appointment]("Name"),
		))
	r.SetPages(*r.NewViewPage(), *r.NewCreatePage(), *r.NewEditPage())
	return r
}

func GenerateMockAppointments() []Appointment {
	appointments := make([]Appointment, 0)

	for i := 1; i <= 10; i++ {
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
