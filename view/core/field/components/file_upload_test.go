package components

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/field"
	fieldcomponents "github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/components/nested"
)

func TestFileUploadRendersLiveAttributes(t *testing.T) {
	base := field.NewBaseFormFieldConcrete("csv_file")
	base.DataPathStr = "csv_file"
	base.AttributesMap = templ.Attributes{
		"hx-post":    "/imports/live",
		"hx-trigger": "iridium:file-upload-complete",
	}
	uploader := &FileUpload{FileUploadConcrete: &fieldcomponents.FileUploadConcrete{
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
}

func TestFileUploadKeepsExtensionsOutOfFilePondMimeValidation(t *testing.T) {
	base := field.NewBaseFormFieldConcrete("csv_file")
	base.DataPathStr = "csv_file"
	uploader := &FileUpload{FileUploadConcrete: &fieldcomponents.FileUploadConcrete{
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
