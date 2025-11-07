package appointments

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
)

type TestStruct struct {
	Name string
}

type AppointmentPolicy struct{}

func (_ *AppointmentPolicy) Create(ctx context.CustomContext, appointment *models.Appointment, testStruct *TestStruct) bool {
	logger.Info("create", testStruct.Name)
	return true
}
