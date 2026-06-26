package chart

import (
	"reflect"
	"sync"
)

var chartResolverTypes sync.Map
var chartWidgetFactoryOnce sync.Once

func registerChartResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := chartResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
