package components

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	componentsconfig "github.com/goiridium/iridium/core/field/fields/config"
	"github.com/goiridium/iridium/core/field/fields/nested"
)

func TestFileUploadRendersLiveAttributes(t *testing.T) {
	base := field.NewBaseFormFieldConcrete("csv_file")
	base.DataPathStr = "csv_file"
	base.AttributesMap = templ.Attributes{
		"hx-post":    "/imports/live",
		"hx-trigger": "iridium:file-upload-complete",
	}
	uploader := &FileUpload{FileUploadConcrete: &fields.FileUploadConcrete{
		BaseFormFieldConcrete:    base,
		FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{},
	}}

	var output bytes.Buffer
	if err := fileUploadInner(uploader).Render(context.Background(), &output); err != nil {
		t.Fatalf("render file uploader: %v", err)
	}
	markup := output.String()
	if !strings.Contains(markup, `hx-post="/imports/live"`) || !strings.Contains(markup, `hx-trigger="iridium:file-upload-complete"`) {
		t.Fatalf("expected live attributes on file uploader root, got %s", markup)
	}
	if !strings.Contains(markup, `name="csv_file"`) {
		t.Fatalf("expected the uploader root to identify the live field, got %s", markup)
	}
	rootStart := strings.Index(markup, `x-data="global_file_upload"`)
	if rootStart < 0 {
		t.Fatalf("expected a global file uploader root, got %s", markup)
	}
	rootEnd := strings.Index(markup[rootStart:], ">")
	if rootEnd < 0 || strings.Contains(markup[rootStart:rootStart+rootEnd], `hx-morph-skip`) {
		t.Fatalf("expected the live uploader root to remain morphable, got %s", markup)
	}
	if strings.Count(markup, `hx-morph-skip="true"`) != 1 {
		t.Fatalf("expected a morph to skip only the box FilePond builds, got %s", markup)
	}
	// hx-preserve finds its element by id anywhere in the page, so it would take
	// the box out of another form that has this field too.
	if strings.Contains(markup, `hx-preserve`) {
		t.Fatalf("expected the uploader not to use hx-preserve, got %s", markup)
	}
}

// A limit under 0.005 MB was rounded to 0.00MB, which refuses every file.
func TestFileUploadSendsItsSizeLimitToTheByte(t *testing.T) {
	uploader := &FileUpload{FileUploadConcrete: &fields.FileUploadConcrete{
		BaseFormFieldConcrete:    field.NewBaseFormFieldConcrete("note"),
		FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{MaxFileSizeBytesInt: 4000},
	}}

	var output bytes.Buffer
	if err := fileUploadInner(uploader).Render(context.Background(), &output); err != nil {
		t.Fatalf("render file uploader: %v", err)
	}
	if markup := output.String(); !strings.Contains(markup, `data-max-file-size="4000B"`) {
		t.Fatalf("expected a limit of 4000 bytes, got %s", markup)
	}
}

// The uploader is told the limit that holds: a request of the app carries less
// than this field's own limit.
func TestFileUploadSendsTheLimitOfARequestWhenItIsSmaller(t *testing.T) {
	cfg := config.New()
	cfg.MaxMultiPartFormSizeBytes = 32 << 20
	for own, want := range map[int64]string{
		100 << 20: `data-max-file-size="32505856B"`,
		0:         `data-max-file-size="32505856B"`,
		5 << 20:   `data-max-file-size="5242880B"`,
	} {
		uploader := &FileUpload{FileUploadConcrete: &fields.FileUploadConcrete{
			BaseFormFieldConcrete:    field.NewBaseFormFieldConcrete("film"),
			FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{MaxFileSizeBytesInt: own},
		}}
		var output bytes.Buffer
		if err := fileUploadInner(uploader).Render(config.NewContext(context.Background(), cfg), &output); err != nil {
			t.Fatalf("render file uploader: %v", err)
		}
		if markup := output.String(); !strings.Contains(markup, want) {
			t.Errorf("a limit of %d bytes: want %s in %s", own, want, markup)
		}
	}
}

// The uploader is told how to name the types to the user: by extension, or as
// the app says.
func TestFileUploadSendsTheNamesOfItsTypes(t *testing.T) {
	types := []string{"application/pdf", "application/msword"}
	for name, tc := range map[string]struct {
		config nested.FileUploadConfigConcrete
		want   string
	}{
		"by extension":       {nested.FileUploadConfigConcrete{AllowedMIMETypesArr: types}, `data-accepted-type-names="[&#34;.pdf&#34;,&#34;.doc&#34;]"`},
		"by the app's names": {nested.FileUploadConfigConcrete{AllowedMIMETypesArr: types, AcceptLabelsArr: []string{"PDF", "Word"}}, `data-accepted-type-names="[&#34;PDF&#34;,&#34;Word&#34;]"`},
	} {
		uploader := &FileUpload{FileUploadConcrete: &fields.FileUploadConcrete{
			BaseFormFieldConcrete:    field.NewBaseFormFieldConcrete("contract"),
			FileUploadConfigConcrete: &tc.config,
		}}
		var output bytes.Buffer
		if err := fileUploadInner(uploader).Render(context.Background(), &output); err != nil {
			t.Fatalf("%s: render file uploader: %v", name, err)
		}
		if markup := output.String(); !strings.Contains(markup, tc.want) {
			t.Errorf("%s: want %s in %s", name, tc.want, markup)
		}
	}
}

func TestFileUploadKeepsExtensionsOutOfFilePondMIMEValidation(t *testing.T) {
	base := field.NewBaseFormFieldConcrete("csv_file")
	base.DataPathStr = "csv_file"
	uploader := &FileUpload{FileUploadConcrete: &fields.FileUploadConcrete{
		BaseFormFieldConcrete: base,
		FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{
			AllowedExtensionsArr: []string{".csv"},
		},
	}}

	var output bytes.Buffer
	if err := fileUploadInner(uploader).Render(context.Background(), &output); err != nil {
		t.Fatalf("render file uploader: %v", err)
	}
	markup := output.String()
	if !strings.Contains(markup, `accept=".csv"`) {
		t.Fatalf("expected the native picker to accept CSV files, got %s", markup)
	}
	if !strings.Contains(markup, `data-accepted-types="[]"`) {
		t.Fatalf("expected FilePond MIME validation to exclude extensions, got %s", markup)
	}
	if !strings.Contains(markup, `data-allowed-extensions="[&#34;.csv&#34;]"`) {
		t.Fatalf("expected FilePond extension validation to include CSV files, got %s", markup)
	}
}

// A disabled or read-only upload rendered a fully working uploader: nothing
// in the markup told the script to lock it, so the user could add and remove
// files the server then refused.
func TestLockedFileUploadIsRenderedLocked(t *testing.T) {
	for name, tc := range map[string]struct {
		disabled, readOnly bool
		want               string
	}{
		"editable":  {want: `data-locked="false"`},
		"disabled":  {disabled: true, want: `data-locked="true"`},
		"read-only": {readOnly: true, want: `data-locked="true"`},
	} {
		t.Run(name, func(t *testing.T) {
			base := field.NewBaseFormFieldConcrete("csv_file")
			base.DataPathStr = "csv_file"
			base.DisabledBool = tc.disabled
			base.ReadOnlyBool = tc.readOnly
			uploader := &FileUpload{FileUploadConcrete: &fields.FileUploadConcrete{
				BaseFormFieldConcrete:    base,
				FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{},
			}}
			var output bytes.Buffer
			if err := fileUploadInner(uploader).Render(context.Background(), &output); err != nil {
				t.Fatalf("render file uploader: %v", err)
			}
			if !strings.Contains(output.String(), tc.want) {
				t.Fatalf("expected %s on the uploader, got %s", tc.want, output.String())
			}
		})
	}
}

func TestFileUploadRendersCurrentStateForMorphRecovery(t *testing.T) {
	base := field.NewBaseFormFieldConcrete("csv_file")
	base.DataPathStr = "csv_file"
	base.ValueArr = []string{"f726a71b-cff9-43fa-a31a-8944760ed761"}
	uploader := &FileUpload{FileUploadConcrete: &fields.FileUploadConcrete{
		BaseFormFieldConcrete:    base,
		FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{},
	}}

	var output bytes.Buffer
	if err := fileUploadInner(uploader).Render(context.Background(), &output); err != nil {
		t.Fatalf("render file uploader: %v", err)
	}
	if !strings.Contains(output.String(), `data-current-files="[&#34;f726a71b-cff9-43fa-a31a-8944760ed761&#34;]"`) {
		t.Fatalf("expected the current upload state to be available after a form morph, got %s", output.String())
	}
}

// The uploader learns whether stored files may be removed from data-deletable;
// it was never rendered, so every field offered to remove its files.
func TestFileUploadRendersWhetherStoredFilesAreDeletable(t *testing.T) {
	for _, deletable := range []bool{true, false} {
		base := field.NewBaseFormFieldConcrete("documents")
		base.DataPathStr = "documents"
		uploader := &FileUpload{FileUploadConcrete: &fields.FileUploadConcrete{
			BaseFormFieldConcrete:    base,
			FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{},
			DeletableBool:            deletable,
		}}

		var output bytes.Buffer
		if err := fileUploadInner(uploader).Render(context.Background(), &output); err != nil {
			t.Fatalf("render file uploader: %v", err)
		}
		want := `data-deletable="false"`
		if deletable {
			want = `data-deletable="true"`
		}
		if !strings.Contains(output.String(), want) {
			t.Fatalf("deletable %v: expected %s, got %s", deletable, want, output.String())
		}
	}
}

// FilePond reads how many files to upload at once from
// data-max-parallel-uploads; a field that sets none keeps FilePond's default.
func TestFileUploadRendersItsParallelUploadCount(t *testing.T) {
	for count, want := range map[int]string{0: "", 6: `data-max-parallel-uploads="6"`} {
		base := field.NewBaseFormFieldConcrete("documents")
		base.DataPathStr = "documents"
		uploader := &FileUpload{FileUploadConcrete: &fields.FileUploadConcrete{
			BaseFormFieldConcrete:    base,
			FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{},
			MaxParallelUploadsInt:    count,
		}}

		var output bytes.Buffer
		if err := fileUploadInner(uploader).Render(context.Background(), &output); err != nil {
			t.Fatalf("render file uploader: %v", err)
		}
		markup := output.String()
		if want == "" && strings.Contains(markup, "data-max-parallel-uploads") {
			t.Fatalf("count %d: expected no parallel upload count, got %s", count, markup)
		}
		if want != "" && !strings.Contains(markup, want) {
			t.Fatalf("count %d: expected %s, got %s", count, want, markup)
		}
	}
}

// FilePond copies the input's capture attribute onto its own file input, but
// reads a bare `capture` as off, so Capture() never reached the picker; the
// user and environment modes had no builder at all.
func TestFileUploadRendersTheCaptureFilePondReads(t *testing.T) {
	for name, tc := range map[string]struct {
		capture bool
		mode    componentsconfig.FileUploadCapture
		want    string
	}{
		"off":         {want: ""},
		"browser":     {capture: true, want: ` capture="capture"`},
		"user":        {capture: true, mode: componentsconfig.UserCapture, want: ` capture="user"`},
		"environment": {capture: true, mode: componentsconfig.EnvironmentCapture, want: ` capture="environment"`},
	} {
		t.Run(name, func(t *testing.T) {
			base := field.NewBaseFormFieldConcrete("photo")
			base.DataPathStr = "photo"
			uploader := &FileUpload{FileUploadConcrete: &fields.FileUploadConcrete{
				BaseFormFieldConcrete:    base,
				FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{},
				CaptureBool:              tc.capture,
				CaptureModeStr:           tc.mode,
			}}

			var output bytes.Buffer
			if err := fileUploadInner(uploader).Render(context.Background(), &output); err != nil {
				t.Fatalf("render file uploader: %v", err)
			}
			markup := output.String()
			if tc.want == "" {
				if strings.Contains(markup, ` capture=`) || strings.Contains(markup, ` capture>`) || strings.Contains(markup, ` capture `) {
					t.Fatalf("expected no capture attribute, got %s", markup)
				}
				return
			}
			if !strings.Contains(markup, tc.want) {
				t.Fatalf("expected %s, got %s", tc.want, markup)
			}
		})
	}
}
