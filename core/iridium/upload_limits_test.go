package iridium

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
)

type uploadLimitModel struct {
	Film    string
	Poster  string
	Trailer string
	Subject string
}

// An upload field with a MaxSizeBytes above MaxMultiPartFormSizeBytes never
// took files that big, and only a doc comment said so. An app in development
// says it as it starts, wherever the field's form is.
func TestStartupWarnsOfUploadsLargerThanARequest(t *testing.T) {
	t.Cleanup(func() {
		logger.SetLogger(&logger.StdLogger{})
		logger.SetEnabled(true)
	})
	const film = `The upload field "Film" of the form /films/create/form has a MaxSizeBytes of 100 MB, but takes files up to 31 MB: a request, the rest of the form included, is held to 32 MB. Raise MaxMultiPartFormSizeBytes in the config to take larger files.`
	const poster = `The upload field "Poster" of the form /feedback/form has a MaxSizeBytes of 32 MB`
	for name, tc := range map[string]struct {
		env     config.Env
		request int64
		want    []string
	}{
		"in development": {config.EnvDevelopment, 32 << 20, []string{film, poster}},
		"with room":      {config.EnvDevelopment, 101 << 20, nil},
		"in production":  {config.EnvProduction, 32 << 20, nil},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := config.New()
			cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
			cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
			cfg.AppEnv = tc.env
			cfg.MaxMultiPartFormSizeBytes = tc.request
			recorder := &recordingLogger{}
			logger.SetLogger(recorder)

			mux := http.NewServeMux()
			films := form.New[uploadLimitModel](nil).Schema(layout.NewCard[uploadLimitModel]("Files").Schema(
				fields.NewFileUpload[uploadLimitModel]("Film").MaxSizeBytes(100<<20),
				fields.NewFileUpload[uploadLimitModel]("Subject"),
				// A callback's limit is only known with a request.
				fields.NewFileUpload[uploadLimitModel]("Trailer").MaxSizeBytes(100<<20).
					MaxSizeBytesFn(func(*ctxform.Field[uploadLimitModel]) (int64, error) { return 1 << 20, nil }),
			))
			feedback := form.New[uploadLimitModel](nil).
				Schema(fields.NewFileUpload[uploadLimitModel]("Poster").MaxSizeBytes(32 << 20))
			newTestApp(t, cfg).
				RegisterPanels(panel.New(mux).ID("admin").Path("admin").PanelItems(
					resource.New[uploadLimitModel]("Films").Pages(pages.NewPanelFormPage("Create", "/create", films)),
				)).
				RegisterStandalonePages(pages.NewStandaloneFormPage("Feedback", "feedback", feedback)).
				Initialize(mux)

			var got []string
			for _, warning := range recorder.warnings {
				if strings.Contains(warning, "MaxSizeBytes") {
					got = append(got, warning)
				}
			}
			if len(got) != len(tc.want) {
				t.Fatalf("warned %q, want %d", got, len(tc.want))
			}
			for i, want := range tc.want {
				if !strings.HasPrefix(got[i], want) {
					t.Errorf("warning %d is %q, want %q", i, got[i], want)
				}
			}
		})
	}
}
