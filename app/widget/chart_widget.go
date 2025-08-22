package widget

import "github.com/asosick/iridium/core/widget/resolvable"

func NewChart() *resolvable.ResolvableChartWidget {
	return resolvable.NewResolvableChartWidget("joe").
		SetName("My Chart").
		SetType("line")
}
