package resources

import (
	"time"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
	"gorm.io/gorm"
)

// newLiveDatesPage is a form of date pickers beside live fields, for the
// specs about what a live update does to a picker. It is left out of the
// sidebar.
func newLiveDatesPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("live-dates", "live-dates", getLiveDatesForm(driver)).
		Title("Live dates").
		Description("Date pickers beside live fields").
		NavHidden()
}

func getLiveDatesForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	chosen := func(ctx *ctxform.Field[City], season string) (bool, error) {
		value, err := ctx.GetRawAs[string]("Region")
		return value == season, err
	}
	june := func(day int) time.Time { return time.Date(2026, time.June, day, 0, 0, 0, 0, time.UTC) }
	// Only summer has a limit.
	limit := func(day int) func(ctx *ctxform.Field[City]) (*time.Time, error) {
		return func(ctx *ctxform.Field[City]) (*time.Time, error) {
			summer, err := chosen(ctx, "summer")
			if err != nil || !summer {
				return nil, err
			}
			bound := june(day)
			return &bound, nil
		}
	}
	return form.New[City](driver).
		Schema(
			fields.NewRadio[City]("Region").
				Label("Season").
				Options([]collections.Pair[string, string]{
					{Key: "any", Value: "Any"},
					{Key: "summer", Value: "Summer"},
					{Key: "closed", Value: "Closed"},
				}).
				DefaultValue("any").
				Live(),
			fields.NewInput[City]("Name").
				Live(),
			// Its limits follow the season, and it is disabled in the last.
			fields.NewTime[City]("Founded").
				DefaultValue(june(15)).
				MinDateFn(limit(10)).
				MaxDateFn(limit(20)).
				DisabledFn(func(ctx *ctxform.Field[City]) (bool, error) {
					return chosen(ctx, "closed")
				}),
			// Its value is outside its limits.
			fields.NewTime[City]("Inspected").
				DefaultValue(june(25)).
				MinDate(june(10)).
				MaxDate(june(20)),
			fields.NewTime[City]("Opening").
				Label("The phone's own picker").
				DefaultValue(june(15)).
				ShowTime().
				NativeMobile().
				DisabledFn(func(ctx *ctxform.Field[City]) (bool, error) {
					return chosen(ctx, "closed")
				}),
			// An inline calendar, which flatpickr keeps beside the input.
			fields.NewTime[City]("Festival").
				DefaultValue(june(15)).
				CustomConfig(map[string]any{"inline": true}),
			// An altInput, a second input that flatpickr keeps beside the first.
			fields.NewTime[City]("Anniversary").
				DefaultValue(june(15)).
				CustomConfig(map[string]any{"altInput": true, "altFormat": "F j, Y"}),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}

// newTypedDatesPage is a form of live date pickers that take typed dates, one
// with a 12-hour clock and one with a 24-hour one, and newPhoneDatesPage one of
// pickers that use the phone's own. Both show what the server heard last in
// "Description".
func newTypedDatesPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("typed-dates", "typed-dates", getTypedDatesForm(driver)).
		Title("Typed dates").
		Description("Date pickers that take typed dates").
		NavHidden()
}

// newDayFirstDatesPage is a form of date pickers that take typed dates shown
// day first: one between limits, one whose first day is another's date, one
// with a time on a 12-hour clock, a range, and a time of day between limits.
func newDayFirstDatesPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("day-first-dates", "day-first-dates", getDayFirstDatesForm(driver)).
		Title("Day first dates").
		Description("Date pickers that show the day first").
		NavHidden()
}

// newClockLimitsPage is a form of pickers whose limits have a time: a date and
// time up to 9:14 on June 15, and a time of day stored before it may start.
func newClockLimitsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	clock := func(hour, minute int) time.Time { return time.Date(0, time.January, 1, hour, minute, 0, 0, time.UTC) }
	return pages.NewPanelFormPage[City]("clock-limits", "clock-limits", form.New[City](driver).
		Schema(
			fields.NewTime[City]("Closing").
				ShowTime().
				Time24Hr().
				MaxDate(time.Date(2026, time.June, 15, 9, 14, 0, 0, time.Local)),
			fields.NewTime[City]("Opening").
				HideCalendar().
				Time24Hr().
				DefaultValue(clock(8, 5)).
				MinDate(clock(13, 0)).
				MaxDate(clock(17, 0)),
			fields.NewInput[City]("Name"),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})).
		Title("Clock limits").
		Description("Date pickers whose limits have a time").
		NavHidden()
}

// newDateFilterPage is a table with a date filter that takes typed dates, for
// the cities founded since the one it is given. Its Filters popup holds a
// select and another date. The browser keeps its state between visits.
func newDateFilterPage(source *gormdriver.GormDriver[City]) pages.IPanelPage {
	for name, column := range map[string]string{"Founded": "founded", "Inspected": "inspected"} {
		source.WithFilter(name, func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			since, err := time.Parse("02/01/2006", filter.Get())
			if err != nil {
				return query
			}
			return query.Where(column+" >= ?", since)
		})
	}
	return pages.NewPanelTablePage[City]("date-filter", "date-filter", table.New[City](source).
		ID("date-filter").
		Persist().
		Columns(columns.NewText[City]("Name")).
		Filters(
			filters.NewTime[City]("Founded").DisplayFormat("d/m/Y").AllowInput().AboveTable(),
			filters.NewSelect[City]("Region").Options([]collections.Pair[string, string]{
				{Key: "Edmonton", Value: "Edmonton"},
				{Key: "Kamloops", Value: "Kamloops"},
			}),
			filters.NewTime[City]("Inspected").DisplayFormat("d/m/Y"),
		)).
		Title("Date filter").
		NavHidden()
}

func newPhoneDatesPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("phone-dates", "phone-dates", getPhoneDatesForm(driver)).
		Title("Phone dates").
		Description("Date pickers that use the phone's own").
		NavHidden()
}

func heard(layout string) func(state time.Time, ctx *ctxform.Field[City]) (time.Time, error) {
	return func(state time.Time, ctx *ctxform.Field[City]) (time.Time, error) {
		text := "nothing"
		if !state.IsZero() {
			text = state.Format(layout)
		}
		return state, ctx.Set("Description", text)
	}
}

var quarterPastTwo = time.Date(0, time.January, 1, 14, 15, 0, 0, time.UTC)

func getTypedDatesForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			fields.NewTime[City]("Founded").
				AllowInput().
				Live().
				AfterStateUpdated(heard(time.DateOnly)),
			fields.NewTime[City]("Closing").
				HideCalendar().
				AllowInput().
				DefaultValue(quarterPastTwo).
				Live().
				AfterStateUpdated(heard("15:04")),
			fields.NewTime[City]("Opening").
				HideCalendar().
				Time24Hr().
				AllowInput().
				Live().
				AfterStateUpdated(heard("15:04")),
			fields.NewInput[City]("Description"),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}

func getDayFirstDatesForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	june := func(day int) time.Time { return time.Date(2026, time.June, day, 0, 0, 0, 0, time.UTC) }
	return form.New[City](driver).
		Schema(
			fields.NewTime[City]("Founded").
				DisplayFormat("d/m/Y").
				AllowInput().
				DefaultValue(june(15)).
				MinDate(june(10)).
				MaxDate(june(20)).
				Live().
				AfterStateUpdated(heard(time.DateOnly)),
			fields.NewTime[City]("Inspected").
				DisplayFormat("d/m/Y").
				AllowInput().
				DefaultValue(june(15)),
			fields.NewTime[City]("Closing").
				ShowTime().
				DisplayFormat("d/m/Y h:i K").
				AllowInput(),
			fields.NewTime[City]("Reopened").
				DisplayFormat("d/m/Y").
				AllowInput().
				MinDateFn(func(ctx *ctxform.Field[City]) (*time.Time, error) {
					founded, err := ctx.GetRawAs[time.Time]("Founded")
					if err != nil || founded.IsZero() {
						return nil, err
					}
					return &founded, nil
				}),
			fields.NewTime[City]("Period").
				Range().
				DisplayFormat("d/m/Y").
				AllowInput(),
			fields.NewTime[City]("Opening").
				HideCalendar().
				Time24Hr().
				AllowInput().
				MinDate(time.Date(0, time.January, 1, 9, 0, 0, 0, time.UTC)).
				MaxDate(time.Date(0, time.January, 1, 17, 30, 0, 0, time.UTC)),
			fields.NewInput[City]("Description"),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}

func getPhoneDatesForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			fields.NewTime[City]("Founded").
				NativeMobile().
				Required(),
			fields.NewTime[City]("Closing").
				HideCalendar().
				NativeMobile().
				DefaultValue(quarterPastTwo).
				Live().
				AfterStateUpdated(heard("15:04")),
			fields.NewInput[City]("Description"),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}
