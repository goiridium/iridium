package form_test

import (
	"testing"

	"github.com/goiridium/iridium/core/form"
)

type negativeToggleModel struct {
	ID   uint
	Name string
}

// A negative builder takes an optional bool like any other toggle: false
// undoes it.
func TestNegativeFormBuildersTakeAnOptionalBool(t *testing.T) {
	fd := form.NewForm[negativeToggleModel](nil).
		HideFooter().HideFooter(false).
		DisableReloadAfterSubmit(false).
		DisableSuccessNotification(false).
		WarnOnRecordChange(false)
	if fd.HideFooterBool.GetStatic() {
		t.Error("HideFooter(false) still hides the footer")
	}
	if !fd.ReloadAfterSubmitBool.GetStatic() {
		t.Error("DisableReloadAfterSubmit(false) turned the reload off")
	}
	if fd.SuccessNotificationDisabled || fd.WarnOnRecordChangeBool {
		t.Errorf("DisableSuccessNotification(false) and WarnOnRecordChange(false) gave %v and %v",
			fd.SuccessNotificationDisabled, fd.WarnOnRecordChangeBool)
	}
}
