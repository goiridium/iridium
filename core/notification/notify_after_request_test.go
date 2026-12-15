package notification

import (
	stdctx "context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxbase"
)

// A toast sent from work that outlives its request (an action that starts a
// goroutine and calls Send when it finishes) rendered with the request's
// context, cancelled by then: "notification render failed: context canceled",
// and the user saw an error toast instead of the message.
func TestANotificationRendersAfterItsRequestEnded(t *testing.T) {
	requestCtx, cancel := stdctx.WithCancel(stdctx.Background())
	request := httptest.NewRequest("POST", "/", nil).WithContext(requestCtx)
	ctx := ctxbase.NewContext(request, httptest.NewRecorder())
	cancel()

	cmd := generateNotifyCmd(nil, &ctx, nil, New("Export ready"), "")
	if strings.Contains(cmd.HTML, "notification-error") || !strings.Contains(cmd.HTML, "Export ready") {
		t.Fatalf("the toast rendered as %q", cmd.HTML)
	}
}
