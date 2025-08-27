package widget

import (
	"fmt"

	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/widget/stats"
)

var s = ""

func NewStatWidget() *stats.ResolvableStatsWidget {
	var count int64
	database.DB.Model(&models.User{}).Count(&count)
	widget := stats.NewResolvableStatsWidget("/stats").
		SetStats(
			*stats.NewResolvableStat("user_count").SetTitle("User Count").SetDescription(
				fmt.Sprintf(
					"%d", count,
				),
			).SetIcon("users"),
			*stats.NewResolvableStat("Joe").SetTitle("Barry").SetDescription("Whatever").SetIcon("calendar"),
			*stats.NewResolvableStat("Smith").SetTitle("Larry").SetDescription("Whatever").SetIcon("calendar"),
		)
	return widget
}
