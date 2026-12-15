package field

import (
	"errors"
	"net/http"
	"testing"

	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/i18n"
)

type validationCtx struct {
	pending []string
}

func (validationCtx) Get(string) (string, error)         { return "", errors.New("not found") }
func (validationCtx) GetArr(string) ([]string, error)    { return nil, errors.New("not found") }
func (validationCtx) GetRaw(string) (string, error)      { return "", errors.New("not found") }
func (validationCtx) GetRawArr(string) ([]string, error) { return nil, errors.New("not found") }
func (validationCtx) WillValidate() bool                 { return true }
func (validationCtx) GetRequest() *http.Request          { return nil }
func (ctx validationCtx) PendingFailures() []string      { return ctx.pending }

func TestRunFieldValidationDeduplicatesMessages(t *testing.T) {
	requiredMessage := i18n.T("validation.required")
	result := RunFieldValidation(
		validationCtx{},
		[]string{""},
		[]rules.IRule{rules.Required()},
		[]rules.IRule{rules.Required()},
	)

	if !result.Failed {
		t.Fatal("expected validation to fail")
	}
	if len(result.ValidationMsgs) != 1 {
		t.Fatalf("expected one validation message, got %#v", result.ValidationMsgs)
	}
	if result.ValidationMsgs[0] != requiredMessage {
		t.Fatalf("expected %q, got %q", requiredMessage, result.ValidationMsgs[0])
	}
}

func TestRunFieldValidationDeduplicatesPendingFailures(t *testing.T) {
	requiredMessage := i18n.T("validation.required")
	result := RunFieldValidation(
		validationCtx{pending: []string{requiredMessage}},
		[]string{""},
		[]rules.IRule{rules.Required()},
		nil,
	)

	if len(result.ValidationMsgs) != 1 {
		t.Fatalf("expected one validation message, got %#v", result.ValidationMsgs)
	}
}
