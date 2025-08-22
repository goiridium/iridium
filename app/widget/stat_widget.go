package widget

import "github.com/asosick/iridium/core/widget/stats"

func NewStatWidget() *stats.ResolvableStatsWidget {
	widget := stats.NewResolvableStatsWidget("/stats").
		SetStats(
			*stats.NewResolvableStat("title").SetTitle("Hello").SetDescription("Whatever").SetIcon("calendar"),
			*stats.NewResolvableStat("Joe").SetTitle("Barry").SetDescription("Whatever").SetIcon("calendar"),
			*stats.NewResolvableStat("Smith").SetTitle("Larry").SetDescription("Whatever").SetIcon("calendar"),
		)
	return widget
}
