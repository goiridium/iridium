package pages_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/core/widget/chart"
	"github.com/goiridium/iridium/core/widget/formwidget"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/goiridium/iridium/core/widget/tablewidget"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

const widgetErrorText = "error rendering this component"

// statusError is an app's error that declares the status it answers with.
type statusError struct{ status int }

func (e *statusError) Error() string   { return "the desk is closed to them" }
func (e *statusError) HTTPStatus() int { return e.status }

// serveWidgets serves request the page /reports, with widgets around its
// content, and returns the response with the errors the app's reporter was
// told of.
func serveWidgets(t *testing.T, reports *pages.CustomPanelPage, request *http.Request) (*httptest.ResponseRecorder, []error) {
	t.Helper()
	defaults.RegisterDefaultViews()
	configureFormState(t)
	var reported []error
	apptest.Config().ErrorReporter = func(_ *http.Request, err error) { reported = append(reported, err) }
	reports.CompileRoute("")
	mux := http.NewServeMux()
	reports.RegisterRoutes(wrapper.NewGeneralMux(mux))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response, reported
}

func getReports() *http.Request { return httptest.NewRequest(http.MethodGet, "/reports", nil) }

// visits is a widget that works, to stand beside one that fails.
func visits(slug string) *stats.StatsWidgetResolvable {
	return stats.New(slug).Stats(stats.NewStat("").Title("Visits in " + slug).Description("42"))
}

// One widget whose callback failed answered for the whole page: a chart whose
// service was down took the stats, the other charts and the tables beside it
// down with it. Its place shows the rendering error now, under its label and
// in its columns, the app's reporter is told what failed, and the rest of the
// page is there. What failed isn't shown to the user.
func TestAFailingWidgetLeavesTheRestOfItsPage(t *testing.T) {
	down := errors.New("the analytics service is down")
	for name, failing := range map[string]widget.IWidgetResolvable{
		"a stat's callback": stats.New("traffic").Label("Traffic").
			Stats(stats.NewStat("").DescriptionFn(func(*ctxwidget.Widget) (string, error) { return "", down })),
		"a chart's callback": chart.New[*ctxwidget.Widget]("traffic").Label("Traffic").
			ChartDataFn(func(*ctxwidget.Widget) (map[string]any, error) { return nil, down }),
		"a table's callback": tablewidget.New("traffic", table.New[hiddenWidgetRecord](slicedriver.New(&[]hiddenWidgetRecord{}, nil)).
			TitleFn(func(*ctxdriver.Table) (string, error) { return "", down })).Label("Traffic"),
		"a table's driver": tablewidget.New("traffic", table.New[hiddenWidgetRecord](nil).
			DriverFn(func(*ctxdriver.TableResolve) (driver.IDriver[hiddenWidgetRecord], error) { return nil, down })).Label("Traffic"),
		"a form's record": formwidget.New("traffic", form.New[hiddenWidgetRecord](nil).
			FillModel(func(*ctxform.FormSubmit[hiddenWidgetRecord]) (*hiddenWidgetRecord, error) { return nil, down }).
			Schema(fields.NewInput[hiddenWidgetRecord]("Status"))).Label("Traffic"),
		"a form field's callback": formwidget.New("traffic", form.New[hiddenWidgetRecord](nil).
			Schema(fields.NewInput[hiddenWidgetRecord]("Status").
				LabelFn(func(*ctxform.Field[hiddenWidgetRecord]) (string, error) { return "", down }))).Label("Traffic"),
		"a panic": chart.New[*ctxwidget.Widget]("traffic").Label("Traffic").
			ChartDataFn(func(*ctxwidget.Widget) (map[string]any, error) { panic(down) }),
	} {
		t.Run(name, func(t *testing.T) {
			response, reported := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").
				HeaderWidgets(visits("Canada"), failing).
				FooterWidgets(visits("Quebec")), getReports())

			body := response.Body.String()
			if response.Code != http.StatusOK {
				t.Fatalf("the page answered %d, want 200; body %.300q", response.Code, body)
			}
			for _, neighbour := range []string{"Visits in Canada", "Visits in Quebec"} {
				if !strings.Contains(body, neighbour) {
					t.Errorf("the page lost the widget %q", neighbour)
				}
			}
			if got := strings.Count(body, widgetErrorText); got != 1 {
				t.Errorf("the page shows the rendering error %d times, want once", got)
			}
			if !strings.Contains(body, ">Traffic</h2>") {
				t.Error("the failed widget's place doesn't show its label")
			}
			if strings.Contains(body, down.Error()) {
				t.Error("the page shows what failed to its user")
			}
			if len(reported) != 1 || !errors.Is(reported[0], down) || !strings.Contains(reported[0].Error(), `widget "/reports/traffic"`) {
				t.Errorf("the reporter was told %v, want once that the widget failed, with the cause", reported)
			}
		})
	}
}

// A failed widget keeps the columns it takes in the page's grid, so the
// widgets around it stay where they are.
func TestAFailedWidgetKeepsItsColumns(t *testing.T) {
	cells := func(data func(*ctxwidget.Widget) (map[string]any, error)) []string {
		response, _ := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").
			HeaderColumns(map[string]int{"md": 3}).
			HeaderWidgets(visits("Canada"),
				chart.New[*ctxwidget.Widget]("traffic").Span(map[string]int{"md": 2}).ChartDataFn(data),
				visits("Quebec").SpanFull()), getReports())
		if response.Code != http.StatusOK {
			t.Fatalf("status %d, want 200", response.Code)
		}
		return regexp.MustCompile(`<div class="col-span-[^"]*"`).FindAllString(response.Body.String(), -1)
	}
	want := cells(func(*ctxwidget.Widget) (map[string]any, error) { return nil, nil })
	if len(want) != 3 {
		t.Fatalf("the page has %d widget cells, want 3", len(want))
	}
	got := cells(func(*ctxwidget.Widget) (map[string]any, error) { return nil, errors.New("down") })
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("with a failed widget the cells are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The rendering error in a widget's place says that there is a widget. One
// the user isn't meant to see, or that can't tell whether they are, is left
// out instead.
func TestAFailedWidgetTheUserMayNotSeeIsLeftOut(t *testing.T) {
	down := errors.New("the roles can't be read")
	salaries := func() *chart.ChartWidgetResolvable[*ctxwidget.Widget] {
		return chart.New[*ctxwidget.Widget]("salaries").Label("Salaries")
	}
	for name, test := range map[string]struct {
		widget   widget.IWidgetResolvable
		reported error
	}{
		"its HiddenFn fails":   {salaries().HiddenFn(func(*ctxwidget.Widget) (bool, error) { return false, down }), down},
		"its VisibleFn fails":  {salaries().VisibleFn(func(*ctxwidget.Widget) (bool, error) { return true, down }), down},
		"its HiddenFn panics":  {salaries().HiddenFn(func(*ctxwidget.Widget) (bool, error) { panic(down) }), down},
		"its data is a denial": {salaries().ChartDataFn(func(*ctxwidget.Widget) (map[string]any, error) { return nil, &statusError{http.StatusForbidden} }), nil},
	} {
		t.Run(name, func(t *testing.T) {
			response, reported := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").
				HeaderWidgets(visits("Canada"), test.widget), getReports())
			body := response.Body.String()
			if response.Code != http.StatusOK || !strings.Contains(body, "Visits in Canada") {
				t.Fatalf("the page answered %d, want 200 with its other widget; body %.300q", response.Code, body)
			}
			if strings.Contains(body, widgetErrorText) || strings.Contains(body, "Salaries") {
				t.Error("the page tells its user of a widget they may not see")
			}
			if test.reported == nil && len(reported) != 0 {
				t.Errorf("the reporter was told of a denial: %v", reported)
			}
			if test.reported != nil && (len(reported) != 1 || !errors.Is(reported[0], test.reported)) {
				t.Errorf("the reporter was told %v, want once the error", reported)
			}
		})
	}
}

// A panic in a widget's callback reaches the reporter with its stack, as one
// Recovery catches does.
func TestAWidgetsPanicIsReportedWithItsStack(t *testing.T) {
	_, reported := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").
		HeaderWidgets(stats.New("traffic").Stats(stats.NewStat("").
			DescriptionFn(func(*ctxwidget.Widget) (string, error) {
				var totals map[string]int
				totals["today"]++
				return "", nil
			}))), getReports())
	var panicked *report.Panic
	if len(reported) != 1 || !errors.As(reported[0], &panicked) || !strings.Contains(string(panicked.Stack), "widget_answers_for_itself_test.go") {
		t.Fatalf("the reporter was told %v, want the panic with the callback in its stack", reported)
	}
}

// What a widget asked of the browser before it failed goes with it: the page
// would send its user away, for a widget that isn't there.
func TestAFailedWidgetsRedirectGoesWithIt(t *testing.T) {
	response, _ := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(
		stats.New("canada").Stats(stats.NewStat("").DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
			ctx.Trigger("counted", nil)
			return "42", nil
		})),
		stats.New("quebec").Stats(stats.NewStat("").DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
			ctx.Trigger("greeted", nil)
			ctx.Redirect("/setup")
			return "", errors.New("down")
		}))), getReports())
	if response.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", response.Code)
	}
	if location := response.Header().Get("HX-Location"); location != "" {
		t.Errorf("the page follows the failed widget's redirect: %s", location)
	}
	if events := response.Header().Get("HX-Trigger"); !strings.Contains(events, "counted") || strings.Contains(events, "greeted") {
		t.Errorf("HX-Trigger is %q, want the other widget's event only", events)
	}
}

// A callback cut short because the browser went to another page is not a
// failure: nobody waits for the page, and an app's error tracker filled with
// "context canceled". The widgets after it aren't loaded.
func TestAPageItsBrowserLeftIsNotAFailure(t *testing.T) {
	ctx, leave := context.WithCancel(context.Background())
	loaded := false
	_, reported := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(
		stats.New("canada").Stats(stats.NewStat("").DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
			leave()
			return "", ctx.GetRequest().Context().Err()
		}))).FooterWidgets(
		stats.New("quebec").Stats(stats.NewStat("").DescriptionFn(func(*ctxwidget.Widget) (string, error) {
			loaded = true
			return "42", nil
		}))).WidgetsOneAtATime(), getReports().WithContext(ctx))
	if len(reported) != 0 {
		t.Errorf("the reporter was told of a page its browser left: %v", reported)
	}
	if loaded {
		t.Error("the page loaded another widget for a browser that had left")
	}
}

// A callback of the page itself still fails the page, and its widgets aren't
// loaded for it.
func TestAPagesOwnCallbackStillFailsThePage(t *testing.T) {
	down := errors.New("the counter is down")
	loaded := false
	response, reported := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").
		HeaderActions(page.NewHeaderAction[any]("export").
			LabelFn(func(*ctxpanel.PanelPage) (string, error) { return "", down })).
		HeaderWidgets(stats.New("canada").Stats(stats.NewStat("").DescriptionFn(func(*ctxwidget.Widget) (string, error) {
			loaded = true
			return "42", nil
		}))), getReports())
	if response.Code != http.StatusInternalServerError || len(reported) != 1 || !errors.Is(reported[0], down) {
		t.Errorf("the page answered %d and reported %v, want 500 with the callback's error", response.Code, reported)
	}
	if loaded {
		t.Error("the page loaded its widgets though it had failed")
	}
}

// Each widget has a copy of the page's request, which its failure is kept by.
// What one makes of the request is still there for the next: its cookie
// sessions, and its body, which can be read only once.
func TestAPagesWidgetsShareItsRequest(t *testing.T) {
	counted := func(slug string) widget.IWidgetResolvable {
		return stats.New(slug).Stats(stats.NewStat("").DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
			visits, err := ctx.Config().CookieStore().Get(ctx.Request, "visits")
			if err != nil {
				return "", err
			}
			count, _ := visits.Values["count"].(int)
			visits.Values["count"] = count + 1
			return fmt.Sprintf("%s for %s is number %d", slug, ctx.Request.FormValue("period"), count+1), nil
		}))
	}
	request := httptest.NewRequest(http.MethodPost, "/reports", strings.NewReader("period=today"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, reported := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").
		HeaderWidgets(counted("canada"), counted("quebec")).
		FooterWidgets(counted("ontario")), request)
	if response.Code != http.StatusOK || len(reported) != 0 {
		t.Fatalf("the page answered %d and reported %v, want 200 with nothing failed", response.Code, reported)
	}
	for _, want := range []string{"canada for today is number 1", "quebec for today is number 2", "ontario for today is number 3"} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("the page doesn't show %q", want)
		}
	}
}

// Only a page answers for a widget in its place: the widget's own routes, a
// table's data and a form's submit, still answer with the error.
func TestAFailingWidgetsOwnRoutesAnswerWithTheError(t *testing.T) {
	down := errors.New("the analytics service is down")
	reports := func() *pages.CustomPanelPage {
		return pages.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(
			tablewidget.New("orders", table.New[hiddenWidgetRecord](nil).
				Columns(columns.NewText[hiddenWidgetRecord]("Status")).
				DriverFn(func(*ctxdriver.TableResolve) (driver.IDriver[hiddenWidgetRecord], error) { return nil, down })),
			formwidget.New("settings", form.New[hiddenWidgetRecord](nil).
				Schema(fields.NewInput[hiddenWidgetRecord]("Status").
					LabelFn(func(*ctxform.Field[hiddenWidgetRecord]) (string, error) { return "", down }))))
	}
	for _, route := range []struct{ method, target string }{
		{http.MethodGet, "/reports/orders/table/data"},
		{http.MethodGet, "/reports/settings/form"},
	} {
		response, reported := serveWidgets(t, reports(), httptest.NewRequest(route.method, route.target, nil))
		if response.Code < http.StatusBadRequest {
			t.Errorf("%s %s answered %d, want the error", route.method, route.target, response.Code)
		}
		if len(reported) != 1 || !errors.Is(reported[0], down) {
			t.Errorf("%s %s reported %v, want the error once", route.method, route.target, reported)
		}
	}
}
