package widget

import "github.com/asosick/iridium/core/widget"
import "github.com/asosick/iridium/core/widget/resolvable"

func NewChart() widget.Widget {
	return resolvable.NewResolvableChartWidget("joe").
		SetName("My Chart").
		SetType("line").
		SetData(map[string]any{
			"labels": []string{"January", "February", "March", "April", "May", "June", "July"},
			"datasets": []map[string]any{
				{
					"label":           "My First dataset",
					"backgroundColor": "rgba(255,99,132,0.2)",
					"borderColor":     "rgba(255,99,132,1)",
					"borderWidth":     1,
					"data":            []int{65, 59, 80, 81, 56, 55, 40},
				},
			},
		})
}
