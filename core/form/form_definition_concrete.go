package form

import (
	"github.com/a-h/templ"

	traits2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/notification"
)

type FormDefinitionConcrete[T any] struct {
	*traits2.Actionable
	OperationStr                     string
	FieldsArr                        []field.IFormFieldResolvable[T]
	FieldsMap                        map[string]field.IFormFieldResolvable[T]
	GridColumnsMap                   map[string]int
	FormHooksArr                     *FormLifecycleHooks[T]
	ModelDriver                      driver.IDriver[T]
	DisabledBool                     bool
	CardBool                         bool
	HideFooterBool                   bool
	ReloadAfterSubmitBool            bool
	ReloadModalParentAfterSubmitBool bool
	RerenderAfterSubmitBool          bool
	WarnOnRecordChangeBool           bool
	SuccessNotificationObj           *notification.Notification
	SuccessNotificationDisabled      bool
	RequiresConfirmationBool         bool
	ConfirmationTitleStr             string
	ConfirmationMessageStr           string
	SubmitLabelStr                   string
	SubmitTooltipStr                 string
	SubmitButtonComponent            templ.Component
	WarnOnUnsavedChangesBool         bool
	StateSchemaVersion               uint16
	DormantStatePaths                []string
}

// AcceptedFieldsNames returns a list of field name that were defined apart of the form.
// This is to ensure crafty users don't submit forms with additional fields that don't map
// to the underlying struct in an effort to overwrite fields by guessing the underlying struct's fields.
func (fd *FormDefinitionConcrete[T]) AcceptedFieldsNames() collections.Set[string] {
	set := collections.SetOf[string]()
	for key, _ := range fd.FieldsMap {
		set.Add(key)
	}
	return set
}

func (fd *FormDefinitionConcrete[T]) GetFields() []field.IFormFieldResolvable[T] {
	return fd.FieldsArr
}
