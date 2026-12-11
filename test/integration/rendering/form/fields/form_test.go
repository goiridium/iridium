package fields_test

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/gorilla/sessions"
)

type ElementCheck struct {
	Selector          string
	Missing           bool
	Attributes        map[string]string // Exact match for attributes (e.g., hx-post)
	MissingAttributes collections.Set[string]
	Classes           []string // specific Tailwind classes that must exist (order agnostic)
	Closest           string
	Text              string // Optional inner text check
}

type FormTestCase struct {
	Name   string
	Form   *form.FormDefinitionResolvable[BasicModel]
	Checks []ElementCheck
}

// Every rendered form issues a sealed form-state checkpoint, which needs an
// encryption key and a session store to bind the checkpoint to.
func TestMain(m *testing.M) {
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	apptest.SetConfig(cfg)
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	m.Run()
}

func setup() {
	batch.RegisterUserType[BasicModel]()
	iridium.InitDefaultBootstraps()
}

func getDriver() *slicedriver.SliceDriver[BasicModel] {
	return slicedriver.New[BasicModel](&[]BasicModel{
		{Id: 1, Name: "Apple"},
	}, nil)
}

func execute(t *testing.T, testCase FormTestCase) {
	// 1. Render logic
	mux := http.NewServeMux()
	registerNewForm(mux, testCase.Form)

	req := httptest.NewRequest(http.MethodGet, "/create/form", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", w.Code)
	}

	// 2. Assertions
	verifyHTML(t, w.Body.String(), testCase.Checks)
}

func verifyHTML(t *testing.T, htmlBody string, checks []ElementCheck) {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		t.Fatalf("Failed to parse HTML: %v", err)
	}

	for _, check := range checks {
		selection := doc.Find(check.Selector)

		// 1. Check Existence
		if check.Missing {
			if selection.Length() > 0 {
				t.Errorf("FAIL: Selector %q should not exist in HTML", check.Selector)
			}
			continue
		}
		if selection.Length() == 0 {
			t.Errorf("FAIL: Selector %q not found in HTML", check.Selector)
			continue
		}

		if check.Closest != "" {
			parent := selection.Closest(check.Closest)
			if parent.Length() == 0 {
				t.Errorf("[%s] Could not find ancestor matching %q", check.Selector, check.Closest)
				continue
			}
			selection = parent
		}

		// 2. Check Attributes (Exact Match)
		for key, expectedVal := range check.Attributes {
			// Check attributes are present
			actualVal, exists := selection.Attr(key)
			if !exists {
				t.Errorf("[%s] Missing attribute: %s", check.Selector, key)
			} else if actualVal != expectedVal && !matchesGeneratedFEIDURL(key, actualVal, expectedVal) {
				t.Errorf("[%s] Attribute %s mismatch.\nExpected: %q\nGot:      %q",
					check.Selector, key, expectedVal, actualVal)
			}
		}

		// Check certain attributes aren't present
		for _, missingAttr := range check.MissingAttributes.ToSlice() {
			_, exists := selection.Attr(missingAttr)
			if exists {
				t.Errorf("[%s] Unexpected attribute: %s", check.Selector, missingAttr)
			}
		}

		// 3. Check Classes (Contains)
		if len(check.Classes) > 0 {
			classStr, _ := selection.Attr("class")
			classes := strings.Fields(classStr)
			for _, reqClass := range check.Classes {
				found := slices.Contains(classes, reqClass)
				if !found {
					t.Errorf("[%s] Missing expected class: %q. (Found: %s)",
						check.Selector, reqClass, classStr)
				}
			}
		}

		// 4. Check Text
		if check.Text != "" {
			actualText := strings.TrimSpace(selection.Text())
			if actualText != check.Text {
				t.Errorf("[%s] Text mismatch. Expected %q, got %q",
					check.Selector, check.Text, actualText)
			}
		}
	}
}

func matchesGeneratedFEIDURL(attribute, actual, expected string) bool {
	if attribute != "hx-post" {
		return false
	}
	parsed, err := url.Parse(actual)
	if err != nil || parsed.Path != expected {
		return false
	}
	query := parsed.Query()
	return len(query) == 1 && query.Get("feid") != ""
}
