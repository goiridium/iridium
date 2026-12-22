package pages_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/core/widget/chart"
	"github.com/goiridium/iridium/core/widget/formwidget"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/goiridium/iridium/core/widget/tablewidget"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/goiridium/iridium/network/wrapper"
)

// counted is a stat widget whose value load works out.
func counted(slug string, load func(ctx *ctxwidget.Widget) error) widget.IWidgetResolvable {
	return stats.New(slug).Stats(stats.NewStat("").DescriptionFn(func(ctx *ctxwidget.Widget) (string, error) {
		return "Counted in " + slug, load(ctx)
	}))
}

// A page loaded its widgets one after another, so a dashboard of six that each
// wait a second on another service took six. They load at the same time, and
// keep their order on the page whichever is ready first.
func TestAPagesWidgetsLoadAtTheSameTime(t *testing.T) {
	var loading sync.WaitGroup
	loading.Add(3)
	lastIsReady := make(chan struct{})
	load := func(ready func() error) func(*ctxwidget.Widget) error {
		return func(*ctxwidget.Widget) error {
			loading.Done()
			all := make(chan struct{})
			go func() { loading.Wait(); close(all) }()
			select {
			case <-all:
				return ready()
			case <-time.After(5 * time.Second):
				return errors.New("the other widgets aren't loading")
			}
		}
	}
	response, reported := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").
		HeaderWidgets(
			counted("canada", load(func() error { <-lastIsReady; return nil })),
			counted("quebec", load(func() error { return nil }))).
		FooterWidgets(counted("ontario", load(func() error { close(lastIsReady); return nil }))), getReports())

	if len(reported) != 0 || response.Code != http.StatusOK {
		t.Fatalf("the page answered %d and reported %v, want 200 with nothing failed", response.Code, reported)
	}
	if order, want := countedOn(response), []string{"canada", "quebec", "ontario"}; !slices.Equal(order, want) {
		t.Errorf("the page shows its widgets in the order %v, want %v", order, want)
	}
}

// countedOn returns the slugs of the counted widgets a page shows, in order.
func countedOn(response *httptest.ResponseRecorder) []string {
	var slugs []string
	for _, match := range regexp.MustCompile(`Counted in ([\w-]+)`).FindAllStringSubmatch(response.Body.String(), -1) {
		slugs = append(slugs, match[1])
	}
	return slices.Compact(slugs)
}

// One page load doesn't take every connection an app's database pool has: a
// long page's widgets load some at a time.
func TestAPageLoadsOnlySomeWidgetsAtOnce(t *testing.T) {
	var now, most atomic.Int32
	var widgets []widget.IWidgetResolvable
	for i := range 40 {
		widgets = append(widgets, counted(fmt.Sprintf("site-%d", i), func(*ctxwidget.Widget) error {
			running := now.Add(1)
			defer now.Add(-1)
			for seen := most.Load(); running > seen && !most.CompareAndSwap(seen, running); seen = most.Load() {
			}
			time.Sleep(2 * time.Millisecond)
			return nil
		}))
	}
	response, _ := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(widgets...), getReports())
	if got := len(countedOn(response)); got != 40 {
		t.Errorf("the page shows %d widgets, want 40", got)
	}
	if most.Load() < 2 || most.Load() > 8 {
		t.Errorf("%d widgets loaded at the same time, want some, and no more than 8", most.Load())
	}
}

// What a callback does to the request or the response is a map another
// widget's may be writing to at that moment, which ends the process. Each
// widget has its own, and what they did reaches the browser together.
func TestWidgetsLoadingTogetherKeepOutOfEachOthersWay(t *testing.T) {
	var widgets []widget.IWidgetResolvable
	for i := range 8 {
		slug := fmt.Sprintf("site-%d", i)
		widgets = append(widgets, counted(slug, func(ctx *ctxwidget.Widget) error {
			for range 50 {
				if got := ctx.Request.FormValue("period"); got != "today" {
					return fmt.Errorf("the period is %q", got)
				}
				ctx.Trigger("counted-"+slug, map[string]string{"site": slug})
				ctx.Writer.Header().Set("X-Last-Counted", slug)
				visits, err := ctx.Config().CookieStore().Get(ctx.Request, "visits")
				if err != nil {
					return err
				}
				count, _ := visits.Values["count"].(int)
				visits.Values["count"] = count + 1
			}
			http.SetCookie(ctx.Writer, &http.Cookie{Name: slug, Value: "seen"})
			http.SetCookie(ctx.Writer, &http.Cookie{Name: "last", Value: slug})
			return nil
		}))
	}
	response, reported := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(widgets...),
		httptest.NewRequest(http.MethodGet, "/reports?period=today", nil))
	if len(reported) != 0 || response.Code != http.StatusOK {
		t.Fatalf("the page answered %d and reported %v, want 200 with nothing failed", response.Code, reported)
	}
	var events map[string]map[string]string
	if err := json.Unmarshal([]byte(response.Header().Get("HX-Trigger")), &events); err != nil {
		t.Fatalf("HX-Trigger %q: %v", response.Header().Get("HX-Trigger"), err)
	}
	cookies := map[string][]string{}
	for _, cookie := range response.Result().Cookies() {
		cookies[cookie.Name] = append(cookies[cookie.Name], cookie.Value)
	}
	for i := range 8 {
		slug := fmt.Sprintf("site-%d", i)
		if events["counted-"+slug]["site"] != slug {
			t.Errorf("the browser wasn't sent %s's event: %v", slug, events)
		}
		if !slices.Equal(cookies[slug], []string{"seen"}) {
			t.Errorf("%s's cookie was sent as %v, want once", slug, cookies[slug])
		}
	}
	// Of a header or cookie they all set, the last on the page wins.
	if got := response.Header().Values("X-Last-Counted"); !slices.Equal(got, []string{"site-7"}) {
		t.Errorf("X-Last-Counted is %v, want the last widget's", got)
	}
	if !slices.Equal(cookies["last"], []string{"site-7"}) {
		t.Errorf("the cookie they all set was sent as %v, want once, the last widget's", cookies["last"])
	}
}

// Every kind of widget loads beside the others, and beside those of other
// requests for the page, whatever they share: a driver, a record, a language,
// the signed-in user, the page's nonce.
func TestEveryKindOfWidgetLoadsWithTheOthers(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if pool, err := db.DB(); err != nil {
		t.Fatal(err)
	} else {
		// Each connection to :memory: has a database of its own.
		pool.SetMaxOpenConns(1)
	}
	if err := db.AutoMigrate(&hiddenWidgetRecord{}); err != nil {
		t.Fatal(err)
	}
	rows := []hiddenWidgetRecord{{ID: 1, Status: "open"}, {ID: 2, Status: "paid"}}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	var widgets []widget.IWidgetResolvable
	for i := range 3 {
		for kind, records := range map[string]driver.IDriver[hiddenWidgetRecord]{
			"kept": slicedriver.New(&rows, nil), "stored": gormdriver.New[hiddenWidgetRecord](db),
		} {
			widgets = append(widgets,
				tablewidget.New(fmt.Sprintf("%s-table-%d", kind, i), table.New[hiddenWidgetRecord](nil).
					DriverFn(func(*ctxdriver.TableResolve) (driver.IDriver[hiddenWidgetRecord], error) { return records, nil }).
					TitleFn(func(*ctxdriver.Table) (string, error) { return fmt.Sprintf("Table %s %d", kind, i), nil }).
					Columns(columns.NewText[hiddenWidgetRecord]("Status").Sortable().Searchable()).
					Filters(filters.NewSelect[hiddenWidgetRecord]("Status").
						Options([]collections.Pair[string, string]{{Key: "open", Value: "Open"}, {Key: "paid", Value: "Paid"}}))),
				formwidget.New(fmt.Sprintf("%s-form-%d", kind, i), form.New(records).
					FillModel(func(ctx *ctxform.FormSubmit[hiddenWidgetRecord]) (*hiddenWidgetRecord, error) {
						return records.FindByID(ctx.Request.Context(), "1")
					}).
					Schema(fields.NewSelect[hiddenWidgetRecord]("Status").
						LabelFn(func(*ctxform.Field[hiddenWidgetRecord]) (string, error) {
							return fmt.Sprintf("Form %s %d", kind, i), nil
						}).
						OptionsFn(func(*ctxform.Field[hiddenWidgetRecord]) ([]collections.Pair[string, string], error) {
							return []collections.Pair[string, string]{{Key: "open", Value: "Open"}, {Key: "paid", Value: "Paid"}}, nil
						}))))
		}
		widgets = append(widgets,
			chart.New[*ctxwidget.Widget](fmt.Sprintf("chart-%d", i)).
				LabelFn(func(*ctxwidget.Widget) (string, error) { return fmt.Sprintf("Chart %d", i), nil }).
				ChartDataFn(func(*ctxwidget.Widget) (map[string]any, error) {
					return map[string]any{"categories": []string{"May"}, "series": []map[string]any{{"name": "Sales", "data": []int{i + 1}}}}, nil
				}),
			counted(fmt.Sprintf("stat-%d", i), func(*ctxwidget.Widget) error { return nil }))
	}
	defaults.RegisterDefaultViews()
	configureFormState(t)
	reports := pages.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(widgets...)
	reports.CompileRoute("")
	mux := http.NewServeMux()
	reports.RegisterRoutes(wrapper.NewGeneralMux(mux))
	app := middleware.CSRF(mux)

	var requests sync.WaitGroup
	for range 4 {
		requests.Go(func() {
			response := httptest.NewRecorder()
			app.ServeHTTP(response, getReports())
			body := response.Body.String()
			if response.Code != http.StatusOK || strings.Contains(body, widgetErrorText) {
				t.Errorf("the page answered %d, or with a widget that failed", response.Code)
			}
			for i := range 3 {
				for _, want := range []string{"Table kept %d", "Table stored %d", "Form kept %d", "Form stored %d", "Chart %d", "Counted in stat-%d"} {
					if want = fmt.Sprintf(want, i); !strings.Contains(body, want) {
						t.Errorf("the page doesn't show %q", want)
					}
				}
			}
		})
	}
	requests.Wait()
}

// Two forms on the first page a browser opens are the same browser's: the one
// cookie it is sent back with has to answer for both.
func TestFormWidgetsLoadingTogetherBelongToOneBrowser(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	var saved sync.Map
	settings := func(slug string) widget.IWidgetResolvable {
		return formwidget.New(slug, form.New[hiddenWidgetRecord](nil).
			Schema(fields.NewInput[hiddenWidgetRecord]("Status")).
			Action(func(ctx *ctxform.FormSubmit[hiddenWidgetRecord]) error {
				saved.Store(slug, true)
				return nil
			}))
	}
	reports := pages.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(settings("billing"), settings("shipping"), settings("returns"))
	reports.CompileRoute("")
	mux := http.NewServeMux()
	reports.RegisterRoutes(wrapper.NewGeneralMux(mux))
	for name, app := range map[string]http.Handler{"behind the CSRF check": middleware.CSRF(mux), "with no session yet": mux} {
		t.Run(name, func(t *testing.T) {
			saved.Clear()
			page := httptest.NewRecorder()
			app.ServeHTTP(page, getReports())
			tokens := regexp.MustCompile(`name="`+form.StateFieldName+`" value="([^"]+)"`).FindAllStringSubmatch(page.Body.String(), -1)
			if len(tokens) != 3 {
				t.Fatalf("the page answered %d with %d forms, want 3", page.Code, len(tokens))
			}
			for i, slug := range []string{"billing", "shipping", "returns"} {
				submit := httptest.NewRequest(http.MethodPost, "/reports/"+slug+"/form/action",
					strings.NewReader(url.Values{form.StateFieldName: {tokens[i][1]}, "Status": {"open"}}.Encode()))
				submit.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				submit.Header.Set("HX-Request", "true")
				submit.Header.Set("X-CSRF-Token", page.Header().Get("X-CSRF-Token"))
				for _, cookie := range page.Result().Cookies() {
					submit.AddCookie(cookie)
				}
				answer := httptest.NewRecorder()
				app.ServeHTTP(answer, submit)
				if _, ok := saved.Load(slug); !ok || answer.Code != http.StatusOK {
					t.Errorf("submitting the form %s: status %d, saved %v; body %.300q", slug, answer.Code, ok, answer.Body.String())
				}
			}
		})
	}
}

// A callback that panics, or ends its goroutine as a test's FailNow does, is
// on a goroutine of its own, where nothing but the page can catch it: it is its
// widget's failure, whatever else is failing at that moment.
func TestWidgetsLoadingTogetherMayAllPanic(t *testing.T) {
	var widgets []widget.IWidgetResolvable
	for i := range 6 {
		widgets = append(widgets, counted(fmt.Sprintf("site-%d", i), func(*ctxwidget.Widget) error {
			if i%2 == 0 {
				runtime.Goexit()
			}
			panic("no such site")
		}))
	}
	response, reported := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").
		HeaderWidgets(append(widgets, visits("Canada"))...), getReports())
	if body := response.Body.String(); response.Code != http.StatusOK || !strings.Contains(body, "Visits in Canada") {
		t.Fatalf("the page answered %d, want 200 with the widget that works; body %.300q", response.Code, body)
	}
	if len(reported) != 6 {
		t.Fatalf("the reporter was told of %d failures, want 6: %v", len(reported), reported)
	}
	for i, err := range reported {
		if !strings.Contains(err.Error(), fmt.Sprintf(`"/reports/site-%d"`, i)) {
			t.Errorf("failure %d is %v, want them in the order of the page", i, err)
		}
	}
}

// panic(http.ErrAbortHandler) breaks off the response, on purpose, wherever it
// comes from.
func TestAWidgetMayAbortThePage(t *testing.T) {
	defer func() {
		if got := recover(); got != http.ErrAbortHandler {
			t.Errorf("serving the page panicked with %v, want http.ErrAbortHandler", got)
		}
	}()
	serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(visits("Canada"),
		counted("quebec", func(*ctxwidget.Widget) error { panic(http.ErrAbortHandler) })), getReports())
	t.Error("the page was served")
}

// Once the browser has left, the widgets still to come aren't loaded, and the
// page waits for those it began: they may use the request.
func TestAPageStopsLoadingWidgetsWhenItsBrowserLeaves(t *testing.T) {
	ctx, leave := context.WithTimeout(context.Background(), 10*time.Second)
	defer leave()
	var begun, done atomic.Int32
	var widgets []widget.IWidgetResolvable
	for i := range 40 {
		widgets = append(widgets, counted(fmt.Sprintf("site-%d", i), func(ctx *ctxwidget.Widget) error {
			defer done.Add(1)
			if begun.Add(1) == 8 {
				leave()
			}
			<-ctx.Request.Context().Done()
			time.Sleep(time.Millisecond)
			return ctx.Request.Context().Err()
		}))
	}
	_, reported := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(widgets...), getReports().WithContext(ctx))
	if begun.Load() != 8 {
		t.Errorf("%d widgets loaded, want only the 8 begun before the browser left", begun.Load())
	}
	if done.Load() != begun.Load() {
		t.Errorf("the page answered with %d of its widgets still loading", begun.Load()-done.Load())
	}
	if len(reported) != 0 {
		t.Errorf("the reporter was told of a page its browser left: %v", reported)
	}
}

// A page whose widgets share something of the request, a transaction say, asks
// for them one at a time: they load as they did, each seeing what the one
// before it did to the request and the response.
func TestWidgetsOneAtATime(t *testing.T) {
	type cart struct{ items []string }
	type cartKey struct{}
	shared := &cart{}
	var now atomic.Int32
	var widgets []widget.IWidgetResolvable
	for _, slug := range []string{"canada", "quebec", "ontario", "yukon"} {
		widgets = append(widgets, counted(slug, func(ctx *ctxwidget.Widget) error {
			if now.Add(1) != 1 {
				return errors.New("another widget is loading")
			}
			defer now.Add(-1)
			time.Sleep(time.Millisecond)
			held := ctx.Request.Context().Value(cartKey{}).(*cart)
			held.items = append(held.items, slug)
			ctx.Writer.Header().Add("X-Counted", slug)
			if got := ctx.Writer.Header().Values("X-Counted"); len(got) != len(held.items) {
				return fmt.Errorf("the response holds %v after %v", got, held.items)
			}
			visits, err := ctx.Config().CookieStore().Get(ctx.Request, "visits")
			if err != nil {
				return err
			}
			count, _ := visits.Values["count"].(int)
			visits.Values["count"] = count + 1
			if count+1 != len(held.items) {
				return fmt.Errorf("the session counted %d after %v", count+1, held.items)
			}
			return nil
		}))
	}
	request := getReports()
	request = request.WithContext(context.WithValue(request.Context(), cartKey{}, shared))
	// What the CSRF middleware does before the page: the request has sessions.
	if _, err := apptest.Keyed(apptest.Config()).CookieStore().Get(request, "app"); err != nil {
		t.Fatal(err)
	}
	response, reported := serveWidgets(t, pages.NewCustomPanelPage("Reports", "/reports").
		HeaderWidgets(widgets[:3]...).FooterWidgets(widgets[3]).WidgetsOneAtATime(), request)
	if len(reported) != 0 || response.Code != http.StatusOK {
		t.Fatalf("the page answered %d and reported %v, want 200 with nothing failed", response.Code, reported)
	}
	want := []string{"canada", "quebec", "ontario", "yukon"}
	if !slices.Equal(shared.items, want) || !slices.Equal(response.Header().Values("X-Counted"), want) {
		t.Errorf("the widgets loaded as %v and sent %v, want %v", shared.items, response.Header().Values("X-Counted"), want)
	}
}

// Every page with widgets has the option.
var (
	_ interface {
		WidgetsOneAtATime(...bool) *pages.CustomPanelPage
	} = (*pages.CustomPanelPage)(nil)
	_ interface {
		WidgetsOneAtATime(...bool) *pages.PanelTablePage[hiddenWidgetRecord]
	} = (*pages.PanelTablePage[hiddenWidgetRecord])(nil)
	_ interface {
		WidgetsOneAtATime(...bool) *pages.PanelFormPage[hiddenWidgetRecord]
	} = (*pages.PanelFormPage[hiddenWidgetRecord])(nil)
	_ interface {
		WidgetsOneAtATime(...bool) *pages.PanelFormRecordPage[hiddenWidgetRecord]
	} = (*pages.PanelFormRecordPage[hiddenWidgetRecord])(nil)
)
