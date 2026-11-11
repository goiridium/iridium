package chart

import (
	"reflect"
	"sync"

	"github.com/goiridium/iridium/bootstrap"
)

var chartResolverTypes bootstrap.Registrations
var chartWidgetFactoryOnce sync.Once

func registerChartResolverOnce[T any](register func()) {
	chartResolverTypes.Do(reflect.TypeFor[T](), register)
}
