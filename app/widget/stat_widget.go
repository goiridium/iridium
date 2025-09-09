package widget

import (
	"fmt"

	"github.com/asosick/iridium-icons/icon/icons"

	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/widget/stats"
)

var s = ""

func NewStatWidget() *stats.StatsWidgetResolvable {
	var count int64
	database.DB.Model(&models.User{}).Count(&count)
	widget := stats.NewStatsWidgetResolvable("/stats").
		SetStats(
			*stats.NewStatResolvable("user_count").SetTitle("User Count").SetDescription(
				fmt.Sprintf(
					"%d", count,
				),
			).SetIcon(icons.Angry),
			*stats.NewStatResolvable("Joe").SetTitle("Barry").SetDescription("Whatever").SetIcon(icons.Funnel.Copy().SetSize("xl")),
			*stats.NewStatResolvable("Smith").SetTitle("Larry").SetDescription("Whatever").SetIcon(icons.Funnel),
		)
	return widget
}
