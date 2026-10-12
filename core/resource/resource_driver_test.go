package resource

import (
	"reflect"
	"testing"
)

// A resource's Driver and DriverFn were never read: each page's table and
// form uses its own driver, so a resource driver (a scoped DriverFn too) did
// nothing, and GetTable and GetForm always answered nil. They are gone, so
// nobody scopes rows with a setter that does nothing.
func TestResourceHasNoDriverOfItsOwn(t *testing.T) {
	resource := reflect.TypeOf(NewResource[struct{}]("Order"))
	for _, name := range []string{"Driver", "DriverFn", "GetDriver", "GetTable", "GetForm"} {
		if _, ok := resource.MethodByName(name); ok {
			t.Errorf("BaseResource has %s, which nothing reads", name)
		}
	}
}
