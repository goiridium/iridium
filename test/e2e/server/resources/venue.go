package resources

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
)

func init() {
	batch.RegisterUserType[Venue]()
}

// Venue is the display field showcase's model: a value of every kind a
// display field shows. Its rows live in memory.
type Venue struct {
	ID            uint
	Name          string
	Code          string
	Status        string
	Category      string
	Capacity      int
	TicketPrice   float64
	Opened        time.Time
	LastInspected time.Time
	Website       string
	Email         string
	Description   string
	Tags          []string
	Accessible    bool
	Licensed      bool
	Rating        int
	Logo          string
	Gallery       []string
	BrandColor    string
	Palette       []string
	Facts         []collections.Pair[string, string]
	Events        []VenueEvent
	Notes         string
}

// VenueEvent is one of a venue's upcoming events.
type VenueEvent struct {
	Name    string
	Date    time.Time
	Price   float64
	SoldOut bool
}

var venues = []Venue{
	{
		ID: 1, Name: "Harbourfront Hall", Code: "hfh-01", Status: "open", Category: "concert",
		Capacity: 2750, TicketPrice: 64.5,
		Opened:        time.Date(1998, 6, 12, 0, 0, 0, 0, time.UTC),
		LastInspected: time.Date(2026, 10, 28, 14, 45, 0, 0, time.UTC),
		Website:       "https://example.com/harbourfront",
		Email:         "bookings@example.com",
		Description:   "A waterfront concert hall with a sprung timber stage, a 40-metre glass foyer facing the lake and a rooftop terrace that opens for summer matinees.",
		Tags:          []string{"waterfront", "all ages", "licensed bar"},
		Accessible:    true, Licensed: true, Rating: 4,
		Logo:       venueLogo("HH", "#1e3a8a"),
		Gallery:    []string{venueTile("#0ea5e9", "#1e3a8a"), venueTile("#f59e0b", "#b45309"), venueTile("#10b981", "#065f46")},
		BrandColor: "#1e3a8a",
		Palette:    []string{"#1e3a8a", "#0ea5e9", "#f59e0b"},
		Facts: []collections.Pair[string, string]{
			{Key: "Architect", Value: "Ines Moreau"},
			{Key: "Stage", Value: "18 m × 12 m"},
			{Key: "Parking", Value: "Underground, 300 spaces"},
		},
		Events: []VenueEvent{
			{Name: "Lakeside Strings", Date: time.Date(2026, 11, 21, 19, 30, 0, 0, time.UTC), Price: 48, SoldOut: true},
			{Name: "Winter Jazz Night", Date: time.Date(2026, 12, 5, 20, 0, 0, 0, time.UTC), Price: 35.5},
			{Name: "New Year's Gala", Date: time.Date(2026, 12, 31, 21, 0, 0, 0, time.UTC), Price: 120},
		},
	},
	{
		ID: 2, Name: "The Old Mill", Code: "mill-02", Status: "renovating", Category: "theatre",
		Capacity: 420, TicketPrice: 28,
		Opened:     time.Date(1911, 3, 2, 0, 0, 0, 0, time.UTC),
		Website:    "https://example.com/old-mill",
		Tags:       []string{"heritage"},
		Rating:     3,
		Logo:       venueLogo("OM", "#b45309"),
		Palette:    []string{"#b45309"},
		BrandColor: "#b45309",
		Notes:      "Reopens in spring.",
	},
	{
		ID: 3, Name: "Northgate Arena", Code: "nga-03", Status: "closed", Category: "sport",
		Capacity: 18800, TicketPrice: 0,
		Opened:     time.Date(1975, 9, 20, 0, 0, 0, 0, time.UTC),
		Accessible: true, Rating: 2,
		BrandColor: "#be123c",
	},
}

// NewVenueResource is the display field showcase: a list of venues whose
// rows open a view page of display fields, and an edit page mixing display
// fields with inputs.
func NewVenueResource() resource.IResource[Venue] {
	source := slicedriver.NewSliceDriver(&venues, nil)
	view := newVenueViewPage(source)
	return resource.NewResource[Venue]("Venue").
		NavigationLabel("Display fields").
		NavigationIcon(icons.Landmark).
		NavigationGroup("Resources").
		Pages(
			panel.NewPanelTablePage[Venue]("", "", table.NewTable[Venue](source).
				Columns(
					tableComponents.NewTextColumnResolvable[Venue]("Name"),
					tableComponents.NewBadgeColumnResolvable[Venue]("Status"),
					tableComponents.NewTextColumnResolvable[Venue]("Capacity").Numeric(),
				).
				ClickRecordPage(view)).
				Title("Venues").
				Description("Open a venue to see every display field"),
			view,
			newVenueEditPage(source),
		)
}

func newVenueViewPage(source *slicedriver.SliceDriver[Venue]) *panel.PanelFormRecordPage[Venue] {
	details := form.NewForm[Venue](source).
		SchemaColumns(map[string]int{"xs": 1, "lg": 2}).
		Schema(
			layout.NewCardResolvable[Venue]("Overview").
				ColumnSpanFull().
				SchemaColumns(map[string]int{"xs": 1, "sm": 2, "lg": 4}).
				Schema(
					display.NewTextResolvable[Venue]("Name").Copyable(),
					display.NewTextResolvable[Venue]("Code").Prefix("#").Copyable().Tooltip("Click to copy"),
					venueStatusBadge(),
					display.NewBadgeResolvable[Venue]("Category").
						Format(func(value string, _ *ctxForm.Field[Venue]) string { return titleCase(value) }).
						ColorFn(func(value string, _ *ctxForm.Field[Venue]) string {
							return map[string]string{"concert": "#7c3aed", "theatre": "#db2777", "sport": "#0891b2"}[value]
						}),
					display.NewTextResolvable[Venue]("Capacity").Numeric().Suffix(" seats"),
					display.NewTextResolvable[Venue]("TicketPrice").Label("From").Money("CAD").
						Description("CAD, before fees"),
					display.NewTextResolvable[Venue]("Opened").Date(),
					display.NewTextResolvable[Venue]("LastInspected").Label("Last inspected").DateTime().Placeholder("Never"),
				),
			layout.NewCardResolvable[Venue]("Details").
				SchemaColumnsFixed(2).
				Schema(
					display.NewIconResolvable[Venue]("Accessible").Label("Step-free access"),
					display.NewIconResolvable[Venue]("Licensed").Label("Licensed bar"),
					display.NewIconResolvable[Venue]("Rating").
						StateArr(func(ctx *ctxForm.Field[Venue]) []string {
							record, err := ctx.Record()
							if err != nil || record == nil {
								return nil
							}
							stars := make([]string, 5)
							for i := range stars {
								stars[i] = fmt.Sprint(i < record.Rating)
							}
							return stars
						}).
						Format(func(value string, _ *ctxForm.Field[Venue]) string {
							if value == "true" {
								return "Star"
							}
							return "No star"
						}).
						Icon(icons.Star).
						ToneFn(func(value string, _ *ctxForm.Field[Venue]) display.Tone {
							if value == "true" {
								return display.ToneWarning
							}
							return display.ToneMuted
						}).
						Size("sm"),
					display.NewBadgeResolvable[Venue]("Tags").Variant(display.BadgeOutline).Placeholder("No tags"),
					display.NewTextResolvable[Venue]("Website").
						URL(func(value string, _ *ctxForm.Field[Venue]) string { return value }).
						OpenURLInNewTab().
						Placeholder("No website"),
					display.NewTextResolvable[Venue]("Email").
						URL(func(value string, _ *ctxForm.Field[Venue]) string { return "mailto:" + value }).
						Placeholder("No email"),
					display.NewTextResolvable[Venue]("Description").Limit(90).ColumnSpanFull().Placeholder("No description"),
					display.NewTextResolvable[Venue]("Notes").Inline().Placeholder("No notes").ColumnSpanFull(),
				),
			layout.NewCardResolvable[Venue]("Media").
				SchemaColumnsFixed(2).
				Schema(
					display.NewImageResolvable[Venue]("Logo").Circular().Size("lg").Alt("Venue logo").Placeholder("No logo"),
					display.NewImageResolvable[Venue]("Gallery").Size("md").Placeholder("No photos"),
					display.NewColorResolvable[Venue]("BrandColor").Label("Brand colour").Copyable(),
					display.NewColorResolvable[Venue]("Palette").HideText().Placeholder("No palette"),
				),
			layout.NewCardResolvable[Venue]("Facts").
				Schema(
					display.NewKeyValueResolvable[Venue]("Facts").Label("").KeyLabel("Fact").ValueLabel("Detail").
						Placeholder("No facts recorded"),
				),
			layout.NewCardResolvable[Venue]("Upcoming").
				ColumnSpanFull().
				Schema(
					display.NewRepeaterResolvable[Venue]("Events").Label("").
						SchemaColumns(map[string]int{"xs": 1, "sm": 2, "lg": 4}).
						Schema(
							display.NewTextResolvable[Venue]("Name").Label("Event"),
							display.NewTextResolvable[Venue]("Date").DateTime("Mon 2 Jan, 15:04"),
							display.NewTextResolvable[Venue]("Price").Money("CAD"),
							display.NewIconResolvable[Venue]("SoldOut").Label("Sold out").
								IconFn(func(value string, _ *ctxForm.Field[Venue]) *icon.Icon {
									if value == "true" {
										return icons.Lock
									}
									return icons.Ticket
								}).
								Format(func(value string, _ *ctxForm.Field[Venue]) string {
									if value == "true" {
										return "Sold out"
									}
									return "Tickets available"
								}).
								ToneFn(func(value string, _ *ctxForm.Field[Venue]) display.Tone {
									if value == "true" {
										return display.ToneDanger
									}
									return display.ToneSuccess
								}),
						).
						Placeholder("No upcoming events"),
				),
		)
	return panel.NewPanelFormRecordPage[Venue]("view", "{id}/view", details).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[Venue]) string { return ctx.Model.Name }).
		Description("Every display field, on one record")
}

// newVenueEditPage mixes display fields with inputs: the status badge and
// code above the fields a user edits, and a display field of every other kind
// below them, so saving the form shows they stay as they were.
func newVenueEditPage(source *slicedriver.SliceDriver[Venue]) *panel.PanelFormRecordPage[Venue] {
	edit := form.NewForm[Venue](source).
		Schema(
			layout.NewCardResolvable[Venue]("Venue").
				SchemaColumnsFixed(2).
				Schema(
					display.NewTextResolvable[Venue]("Code").Prefix("#"),
					venueStatusBadge(),
					components.NewInputResolvable[Venue, string]("Name").Required().ColumnSpanFull(),
					components.NewTextAreaResolvable[Venue, string]("Notes").ColumnSpanFull(),
				),
			layout.NewCardResolvable[Venue]("On record").
				SchemaColumnsFixed(4).
				Schema(
					display.NewTextResolvable[Venue]("Opened").Date(),
					display.NewIconResolvable[Venue]("Accessible").Label("Step-free access"),
					display.NewImageResolvable[Venue]("Logo").Circular().Size("sm").Alt("Venue logo").Placeholder("No logo"),
					display.NewColorResolvable[Venue]("BrandColor").Label("Brand colour"),
					display.NewKeyValueResolvable[Venue]("Facts").KeyLabel("Fact").ValueLabel("Detail").
						Placeholder("No facts recorded").ColumnSpanFull(),
					display.NewRepeaterResolvable[Venue]("Events").Label("Upcoming").ColumnSpanFull().
						SchemaColumnsFixed(3).
						Schema(
							display.NewTextResolvable[Venue]("Name").Label("Event"),
							display.NewTextResolvable[Venue]("Date").DateTime("Mon 2 Jan, 15:04"),
							display.NewTextResolvable[Venue]("Price").Money("CAD"),
						).
						Placeholder("No upcoming events"),
				),
		).
		Action(func(ctx *ctxForm.FormSubmit[Venue]) error {
			_, err := ctx.Save()
			return err
		})
	return panel.NewPanelFormRecordPage[Venue]("edit", "{id}/edit", edit).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[Venue]) string { return "Edit " + ctx.Model.Name }).
		Description("Display fields beside inputs")
}

func venueStatusBadge() *display.BadgeResolvable[Venue] {
	return display.NewBadgeResolvable[Venue]("Status").
		Format(func(value string, _ *ctxForm.Field[Venue]) string { return titleCase(value) }).
		VariantFn(func(value string, _ *ctxForm.Field[Venue]) display.BadgeVariant {
			switch value {
			case "open":
				return display.BadgePrimary
			case "renovating":
				return display.BadgeSecondary
			}
			return display.BadgeDestructive
		}).
		IconFn(func(value string, _ *ctxForm.Field[Venue]) *icon.Icon {
			switch value {
			case "open":
				return icons.DoorOpen
			case "renovating":
				return icons.Hammer
			}
			return icons.DoorClosed
		})
}

func titleCase(value string) string {
	if value == "" {
		return value
	}
	return strings.ToUpper(value[:1]) + value[1:]
}

// venueLogo is a round logo with initials, as a data: URL the panel's
// content security policy allows.
func venueLogo(initials, color string) string {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 96 96"><rect width="96" height="96" fill="` + color +
		`"/><text x="48" y="60" font-family="sans-serif" font-size="36" font-weight="700" fill="white" text-anchor="middle">` +
		initials + `</text></svg>`
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}

// venueTile is a gallery photo stand-in: a gradient tile.
func venueTile(from, to string) string {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 96"><defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="` +
		from + `"/><stop offset="1" stop-color="` + to + `"/></linearGradient></defs><rect width="160" height="96" fill="url(#g)"/></svg>`
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}
