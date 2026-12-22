package rules

import (
	"math"
	"strconv"
	"strings"

	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/internal/words"
)

func cmpFloatAll(cmp func(float64) bool, msg func(ctx ctxrules.ICtxRule) string) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				n, err := parseFiniteFloat(s)
				if err != nil {
					return NewValidationError(Message(ctx, "validation.numeric"))
				}
				if !cmp(n) {
					return NewValidationError(msg(ctx))
				}
			}
			return nil
		},
	}
}

// parseFiniteFloat parses a submitted number. strconv.ParseFloat also accepts
// "NaN" and "Inf", which are not user numbers and compare false (NaN) or
// unbounded (Inf) against every rule bound, and Go's hexadecimal floats
// (0x1p4), which no number input sends; all are rejected here.
func parseFiniteFloat(s string) (float64, error) {
	if strings.ContainsAny(s, "xX") {
		return 0, strconv.ErrSyntax
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, strconv.ErrSyntax
	}
	return n, nil
}

func fmtFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// fieldLabel names the field at path in a message: by its label when the
// rule's context can tell it, by the path's last part in words otherwise.
func fieldLabel(ctx ctxrules.ICtxRule, path string) string {
	if labeler, ok := ctx.(ctxrules.IFieldLabeler); ok {
		if label, found := labeler.FieldLabel(path); found {
			return label
		}
	}
	return words.Label(path)
}
