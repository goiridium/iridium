package logger

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
)

// Many call sites log a message with error text concatenated into it
// (logger.Error("file load failed: " + err.Error())). Every message was used
// as a printf format, so a % in the text (a URL-encoded path, a percentage)
// printed as %!b(MISSING) and the like. A message without arguments is now
// printed as it is.
func TestAMessageWithoutArgumentsIsPrintedAsItIs(t *testing.T) {
	previousOutput, previousFlags := log.Writer(), log.Flags()
	previousLogger, previousEnabled, previousLevel := Log, Enabled(), getLevel()
	previousAsserts := config.Config.EnableInternalAsserts
	t.Cleanup(func() {
		log.SetOutput(previousOutput)
		log.SetFlags(previousFlags)
		SetLogger(previousLogger)
		SetEnabled(previousEnabled)
		SetLevel(previousLevel)
		config.Config.EnableInternalAsserts = previousAsserts
	})
	var out bytes.Buffer
	log.SetOutput(&out)
	log.SetFlags(0)
	SetLogger(&StdLogger{})
	SetEnabled(true)
	SetLevel(config.LogLevelDebug)
	config.Config.EnableInternalAsserts = false

	const text = "file load failed: open /storage/files/report%20q3.pdf: 100% missing"
	Debug(text)
	Info(text)
	Warn(text)
	Error(text)
	Assert(text)
	if got := strings.Count(out.String(), text); got != 5 {
		t.Errorf("the message was printed intact %d times of 5:\n%s", got, out.String())
	}

	out.Reset()
	Error("load %s failed: %v", "report%20q3.pdf", "not found")
	if !strings.Contains(out.String(), "load report%20q3.pdf failed: not found") {
		t.Errorf("a format with arguments printed %q", out.String())
	}

	config.Config.EnableInternalAsserts = true
	defer func() {
		if recovered, _ := recover().(string); !strings.Contains(recovered, text) {
			t.Errorf("the assert panicked with %q", recovered)
		}
	}()
	Assert(text)
}
