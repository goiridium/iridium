package form

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/logger"
)

// debugRecorder keeps the debug lines the logger is given.
type debugRecorder struct {
	mu    sync.Mutex
	lines []string
}

func (r *debugRecorder) Debug(msg string, args ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = append(r.lines, fmt.Sprintf(msg, args...))
}
func (r *debugRecorder) Info(string, ...any)  {}
func (r *debugRecorder) Warn(string, ...any)  {}
func (r *debugRecorder) Error(string, ...any) {}

// An input the form didn't render fails the whole submission, live updates
// included, with a message that says only to reload. The debug line the
// troubleshooting page points to must name that input, so a developer can
// find the markup of theirs that posts it: a custom field in a repeater's
// row named after its field alone posts "kind", not "items[0].kind".
func TestAnUndeclaredControlIsNamedInTheDebugLog(t *testing.T) {
	recorder := &debugRecorder{}
	previousLogger, previousEnabled, previousLevel := logger.Log, logger.Enabled(), logger.GetLevel()
	logger.SetLogger(recorder)
	logger.SetEnabled(true)
	logger.SetLevel(config.LogLevelDebug)
	t.Cleanup(func() {
		logger.SetLogger(previousLogger)
		logger.SetEnabled(previousEnabled)
		logger.SetLevel(previousLevel)
	})

	state := formstate.NewWithIdentity(formstate.Identity{FormID: "form", Operation: "edit"})
	if err := state.SetPresent("items[0].kind", []string{"Mobile"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetSubmissionContract(formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
		Fields: []formstate.FieldContract{
			contractField("items[0].kind", "items[0].kind", formstate.OmissionAccept, []string{"Mobile"}, nil),
		},
	}); err != nil {
		t.Fatal(err)
	}

	_, err := applyCompleteSubmission(formstate.DefaultLimits(), state, map[string][]string{
		"items[0].kind": {"Mobile"}, "kind": {"Home"},
	}, formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion})
	if err == nil {
		t.Fatal("an input the form didn't render was accepted")
	}
	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	for _, line := range recorder.lines {
		if strings.Contains(line, "reason=undeclared_control") && strings.Contains(line, "control=kind ") {
			return
		}
	}
	t.Fatalf("no debug line names the refused input:\n%s", strings.Join(recorder.lines, "\n"))
}
