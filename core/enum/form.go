package enum

type FormOperation string

const (
	FormOperationCreate FormOperation = "create"
	FormOperationEdit   FormOperation = "edit"
	FormOperationView   FormOperation = "view"
)

func (f FormOperation) String() string {
	return string(f)
}
