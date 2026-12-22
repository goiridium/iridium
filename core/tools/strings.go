package tools

import (
	"fmt"
	"reflect"
	"strconv"

	"github.com/goiridium/iridium/internal/modelcycle"
)

// fastToString avoids the heavy overhead of fmt.Sprintf for common types
func FastToString(v reflect.Value) string {
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64)
	case reflect.Invalid:
		return ""
	default:
		// fmt follows slices and maps for ever in a value that holds itself.
		if !v.CanInterface() || modelcycle.Check(v.Interface()) != nil {
			return ""
		}
		return fmt.Sprintf("%v", v.Interface())
	}
}
