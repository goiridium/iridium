package repeater_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/form/options"
)

type allComponentItem struct {
	Input      string
	Radio      string
	Select     string
	Switch     bool
	TextArea   string
	Colour     string
	Time       time.Time
	Range      float64
	FileUpload string
	Custom     string
}

type allComponentRepeaterModel struct {
	Items [2]allComponentItem
}

func init() {
	batch.RegisterUserType[allComponentRepeaterModel]()
}

func newAllComponentContext(data url.Values) *ctxForm.FormSubmit[allComponentRepeaterModel] {
	ctx := ctxForm.NewFormSubmitContext(
		httptest.NewRequest(http.MethodGet, "/", nil),
		httptest.NewRecorder(),
		&allComponentRepeaterModel{},
		enum.FormOperationEdit,
		nil,
	)
	setStateFromValues(ctx, data)
	return ctx
}

func allComponentRepeaterSchema(uploadDriver files.FilePondDriver) *repeater.RepeaterResolvable[allComponentRepeaterModel] {
	return repeater.NewRepeaterResolvable[allComponentRepeaterModel]("Items").
		FixedCount(2).
		Schema(
			components.NewInputResolvable[allComponentRepeaterModel, string]("Input"),
			components.NewRadioResolvable[allComponentRepeaterModel, string]("Radio").
				Options([]collections.Pair[string, string]{{Key: "radio", Value: "Radio"}}),
			components.NewSelectResolvable[allComponentRepeaterModel, string]("Select").
				Options([]collections.Pair[string, string]{{Key: "select", Value: "Select"}}),
			components.NewSwitchResolvable[allComponentRepeaterModel, bool]("Switch").Checkbox(),
			components.NewTextAreaResolvable[allComponentRepeaterModel, string]("TextArea"),
			components.NewColorResolvable[allComponentRepeaterModel, string]("Colour"),
			components.NewTimeResolvable[allComponentRepeaterModel, time.Time]("Time"),
			components.NewRangeResolvable[allComponentRepeaterModel, float64]("Range"),
			components.NewFileUploadResolvable[allComponentRepeaterModel]("FileUpload", uploadDriver),
			components.NewCustomResolvable[allComponentRepeaterModel]("Custom").Component(templ.NopComponent),
		)
}

func TestFixedCountSetsBothRepeaterBounds(t *testing.T) {
	static := repeater.NewRepeaterResolvable[allComponentRepeaterModel]("Static").FixedCount(2)
	if static.MinCardCount.Get(nil) != 2 || static.MaxCardCount.Get(nil) != 2 {
		t.Fatal("FixedCount did not set both bounds to 2")
	}

	dynamic := repeater.NewRepeaterResolvable[allComponentRepeaterModel]("Dynamic").
		FixedCountFn(func(*ctxForm.FormSubmit[allComponentRepeaterModel]) int { return 3 })
	ctx := newAllComponentContext(url.Values{})
	if dynamic.MinCardCount.Get(ctx) != 3 || dynamic.MaxCardCount.Get(ctx) != 3 {
		t.Fatal("FixedCountFn did not resolve both bounds to 3")
	}
}

func TestRepeaterResolvesEverySupportedComponentForFixedArray(t *testing.T) {
	data := url.Values{
		"Items[0].Input":      {"first"},
		"Items[0].Radio":      {"radio"},
		"Items[0].Select":     {"select"},
		"Items[0].Switch":     {"true"},
		"Items[0].TextArea":   {"notes"},
		"Items[0].Colour":     {"#112233"},
		"Items[0].Time":       {"2026-07-30T16:30:00.000"},
		"Items[0].Range":      {"5"},
		"Items[0].FileUpload": {""},
		"Items[0].Custom":     {""},
	}
	ctx := newAllComponentContext(data)
	definition := form.NewForm[allComponentRepeaterModel](nil).
		Schema(allComponentRepeaterSchema(emptyFilePondDriver{}))
	manager := newRepeaterLifecycleManager(
		definition.Resolve(ctx),
		data,
		ctx,
		options.NewIgnoreAllFieldValidation(),
	)

	result, err := manager.RunLoadLifecycle()
	if err != nil {
		t.Fatal(err)
	}

	componentNames := []string{
		"Input", "Radio", "Select", "Switch", "TextArea",
		"Colour", "Time", "Range", "FileUpload", "Custom",
	}
	for index := range 2 {
		for _, name := range componentNames {
			path := fmt.Sprintf("Items[%d].%s", index, name)
			if result.FieldsMap[path] == nil {
				t.Errorf("missing resolved component %q", path)
			}
		}
	}

	switchField, ok := result.FieldsMap["Items[0].Switch"].(*components.SwitchConcrete)
	if !ok {
		t.Fatalf("Items[0].Switch resolved as %T", result.FieldsMap["Items[0].Switch"])
	}
	if !switchField.CheckboxBool {
		t.Fatal("switch Checkbox configuration was not preserved through the repeater copy")
	}
}

// A field's id came from its bare name, so every row rendered the same ids
// and each row's label focused the first row's control.
func TestRepeaterRowFieldsHaveTheirOwnIDs(t *testing.T) {
	data := url.Values{"Items[0].Input": {"first"}, "Items[1].Input": {"second"}}
	ctx := newAllComponentContext(data)
	definition := form.NewForm[allComponentRepeaterModel](nil).
		Schema(allComponentRepeaterSchema(emptyFilePondDriver{}))
	manager := newRepeaterLifecycleManager(definition.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
	result, err := manager.RunLoadLifecycle()
	if err != nil {
		t.Fatal(err)
	}

	seen := map[string]string{}
	for path, resolved := range result.FieldsMap {
		field, ok := resolved.(interface{ GetID() string })
		if !ok || !strings.HasPrefix(path, "Items[") {
			continue
		}
		id := field.GetID()
		if other, taken := seen[id]; taken {
			t.Errorf("%s and %s both have the id %q", other, path, id)
		}
		seen[id] = path
	}
	for path, want := range map[string]string{"Items[0].Input": "Items_0_Input", "Items[1].Input": "Items_1_Input"} {
		if got := result.FieldsMap[path].(interface{ GetID() string }).GetID(); got != want {
			t.Errorf("%s id = %q, want %q", path, got, want)
		}
	}
}

func TestFixedArrayRepeaterRoundTripsEmbeddedStructs(t *testing.T) {
	data := url.Values{
		"Items[0].Input":  {"first"},
		"Items[0].Switch": {"true", "false"},
		"Items[1].Input":  {"second"},
		"Items[1].Switch": {"false"},
	}
	ctx := newAllComponentContext(data)
	var submitted *allComponentRepeaterModel
	definition := form.NewForm[allComponentRepeaterModel](nil).
		Schema(
			repeater.NewRepeaterResolvable[allComponentRepeaterModel]("Items").
				FixedCount(2).
				Schema(
					components.NewInputResolvable[allComponentRepeaterModel, string]("Input"),
					components.NewSwitchResolvable[allComponentRepeaterModel, bool]("Switch"),
				),
		).
		Action(func(ctx *ctxForm.FormSubmit[allComponentRepeaterModel]) error {
			model, err := ctx.FormModel()
			if err != nil {
				return err
			}
			copy := *model
			submitted = &copy
			return nil
		})
	manager := newRepeaterLifecycleManager(
		definition.Resolve(ctx),
		data,
		ctx,
		options.NewIgnoreAllFieldValidation(),
	)

	if _, err := manager.RunActionLifecycle(); err != nil {
		t.Fatal(err)
	}
	want := [2]allComponentItem{
		{Input: "first", Switch: true},
		{Input: "second", Switch: false},
	}
	if submitted == nil || !reflect.DeepEqual(submitted.Items, want) {
		t.Fatalf("submitted Items = %#v, want %#v", submitted, want)
	}
}

type emptyFilePondDriver struct{}

func (emptyFilePondDriver) Process([]*files.FileMetadata, string) (string, error) {
	return "", nil
}
func (emptyFilePondDriver) ProcessForOwner([]*files.FileMetadata, string, string) (string, error) {
	return "", nil
}
func (emptyFilePondDriver) MoveProcessed(string, string) error                 { return nil }
func (emptyFilePondDriver) MoveProcessedForOwner(string, string, string) error { return nil }
func (emptyFilePondDriver) Revert(string, string) error                        { return nil }
func (emptyFilePondDriver) RevertForOwner(string, string, string) error        { return nil }
func (emptyFilePondDriver) Load(http.ResponseWriter, *http.Request, string, string) error {
	return nil
}
func (emptyFilePondDriver) Delete(string, string) error { return nil }
func (emptyFilePondDriver) FindFileByUUID(string, ...string) (string, string, error) {
	return "", "", nil
}
func (emptyFilePondDriver) ListStorageFiles(string) (map[string]*files.FileReadData, error) {
	return map[string]*files.FileReadData{}, nil
}
func (emptyFilePondDriver) ListTempFiles(string) (map[string]*files.FileReadData, error) {
	return map[string]*files.FileReadData{}, nil
}
func (emptyFilePondDriver) ListTempFilesForOwner(string, string) (map[string]*files.FileReadData, error) {
	return map[string]*files.FileReadData{}, nil
}
func (emptyFilePondDriver) CountStorageFiles(string) (int, error) { return 0, nil }
func (emptyFilePondDriver) CountTmpFiles(string) (int, error)     { return 0, nil }
