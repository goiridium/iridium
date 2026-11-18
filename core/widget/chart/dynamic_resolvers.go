package chart

import (
	"reflect"
	"sync"

	"github.com/goiridium/iridium/internal/registry"
)

var chartResolverTypes registry.Registrations
var chartWidgetFactoryOnce sync.Once

func registerChartResolverOnce[T any](register func()) {
	chartResolverTypes.Do(reflect.TypeFor[T](), register)
}
