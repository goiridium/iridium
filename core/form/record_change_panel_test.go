package form_test

import (
	"bufio"
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/sse"
)

// openPanelStream opens an SSE stream on the broker as a stream opened in the
// panel at panelPath, and returns its data lines once it is registered.
func openPanelStream(t *testing.T, serverURL, panelPath string) <-chan string {
	t.Helper()
	ctx, cancel := stdcontext.WithCancel(stdcontext.Background())
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, serverURL+"?panel="+panelPath, nil)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		_ = response.Body.Close()
	})
	reader := bufio.NewReader(response.Body)
	if line, err := reader.ReadString('\n'); err != nil || !strings.HasPrefix(line, ": connection established") {
		t.Fatalf("stream for %s: first line %q (%v)", panelPath, line, err)
	}
	lines := make(chan string, 8)
	go func() {
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			if strings.HasPrefix(line, "data: ") {
				lines <- line
			}
		}
	}()
	time.Sleep(30 * time.Millisecond) // the stream registers after its first flush
	return lines
}

// One broker serves every panel. Saving a record in one panel must warn the
// forms open in that panel, not every signed-in user of another panel (a
// customer portal next to the admin panel).
func TestRecordChangeReachesOnlyTheFormsPanel(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[TestForm]()

	previousBroker := sse.GlobalBroker
	t.Cleanup(func() { sse.GlobalBroker = previousBroker })
	broker := sse.NewBroker().Start()
	sse.GlobalBroker = broker
	streams := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A panel's mount handler puts its path on every request it serves.
		ctx := stdcontext.WithValue(r.Context(), ctxkeys.PanelPath, r.URL.Query().Get("panel"))
		broker.ServeHTTP(w, sse.WithAuthorized(r.WithContext(ctx)))
	}))
	t.Cleanup(streams.Close)
	admin := openPanelStream(t, streams.URL, "/admin")
	portal := openPanelStream(t, streams.URL, "/portal")

	records := []TestForm{{Id: 42, Name: "Original"}}
	definition := form.NewForm[TestForm](slicedriver.NewSliceDriver(&records, &sync.RWMutex{})).
		FEID("customer-form").
		WarnOnRecordChange().
		DisableSuccessNotification().
		Action(func(ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
	resolvable := form.NewFormResolvable[TestForm]("customers/{id}", definition)

	initialRequest := httptest.NewRequest(http.MethodGet, "/customers/42/form", nil)
	initialRequest.SetPathValue("id", "42")
	initialRequest = initialRequest.WithContext(stdcontext.WithValue(initialRequest.Context(), ctxkeys.PanelPath, "/admin"))
	initial, cookies := renderStatefulFormRequest(t, resolvable, initialRequest)
	request := statefulFormRequest[TestForm](t, http.MethodPost, "/customers/42/action?feid=customer-form", initial, cookies, "record-in-admin", nil, nil, nil)
	request.SetPathValue("id", "42")
	request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.PanelPath, "/admin"))
	if _, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		httptest.NewRecorder(), request, resolvers.FormResolverAction, resolvable,
	); err != nil {
		t.Fatal(err)
	}

	select {
	case line := <-admin:
		if !strings.Contains(line, "record-changed") {
			t.Fatalf("the admin stream received %s, want the record change", line)
		}
	case <-time.After(time.Second):
		t.Fatal("the admin panel's stream did not hear about its own record change")
	}
	select {
	case line := <-portal:
		t.Fatalf("the portal's stream received the admin panel's record change: %s", line)
	case <-time.After(300 * time.Millisecond):
	}
}
