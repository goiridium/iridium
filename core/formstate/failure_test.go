package formstate_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/i18n/translations"
)

// A refused structural change (a row another tab already removed, a stale
// limit) leaves the form usable, so it must not tell the user to reload.
func TestRefusedChangeIsADistinctFailure(t *testing.T) {
	err := formstate.NewFailure(formstate.FailureRefused)
	var failure *formstate.Failure
	if !errors.As(err, &failure) || failure.Kind() != formstate.FailureRefused {
		t.Fatalf("refused change kind = %#v", err)
	}
	if err.Error() == formstate.NewFailure(formstate.FailureInvalid).Error() {
		t.Fatalf("refused change reuses the reload message: %q", err.Error())
	}
	if !errors.Is(err, formstate.ErrRefused) || errors.Is(err, formstate.ErrInvalidState) {
		t.Fatalf("refused change unwraps to the wrong sentinel: %v", errors.Unwrap(err))
	}
	if failure.HTTPStatus() != http.StatusBadRequest {
		t.Fatalf("refused change status = %d", failure.HTTPStatus())
	}
}

func TestEveryFailureMessageIsTranslatedInEveryLocale(t *testing.T) {
	catalogues := map[string]map[string]string{
		"en": translations.En, "fr": translations.Fr, "es": translations.Es, "de": translations.De,
		"pt": translations.Pt, "ja": translations.Ja, "ko": translations.Ko, "zh": translations.Zh, "ar": translations.Ar,
	}
	kinds := []formstate.FailureKind{
		formstate.FailureInvalid, formstate.FailureExpired, formstate.FailureTooLarge,
		formstate.FailureConfiguration, formstate.FailureRefused,
	}
	for _, kind := range kinds {
		failure := formstate.NewFailure(kind).(*formstate.Failure)
		key := failure.TranslationKey()
		if english := translations.En[key]; english != failure.Error() {
			t.Errorf("kind %d: English catalogue %q = %q, Error() = %q", kind, key, english, failure.Error())
		}
		for locale, catalogue := range catalogues {
			if catalogue[key] == "" {
				t.Errorf("kind %d: %s has no %q", kind, locale, key)
			}
		}
	}
}
