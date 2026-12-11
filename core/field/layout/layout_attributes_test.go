package layout_test

import (
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	"github.com/goiridium/iridium/internal/apptest"
)

// Every layout's Attributes took a map[string]any for a value stored as
// templ.Attributes, so the setter refused it: a panic when the form was
// defined in development, and the attributes silently dropped in production.
func TestLayoutAttributesAreKept(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	apptest.Config().AppEnv = config.EnvDevelopment

	attrs := templ.Attributes{"data-layout": "kept"}
	name := func() *fields.InputResolvable[renderIsolationModel] {
		return fields.NewInput[renderIsolationModel]("Name")
	}
	for kind, build := range map[string]func() field.IFormFieldResolvable[renderIsolationModel]{
		"card": func() field.IFormFieldResolvable[renderIsolationModel] {
			return layout.NewCard[renderIsolationModel]("Box").Attributes(attrs)
		},
		"fieldset": func() field.IFormFieldResolvable[renderIsolationModel] {
			return layout.NewFieldSet[renderIsolationModel]("Set").Attributes(attrs)
		},
		"grid": func() field.IFormFieldResolvable[renderIsolationModel] {
			return layout.NewGrid[renderIsolationModel]("Grid").Attributes(attrs)
		},
		"repeater": func() field.IFormFieldResolvable[renderIsolationModel] {
			return repeater.NewRepeater[renderIsolationModel]("Rows").Attributes(attrs).Schema(name())
		},
		"tab container": func() field.IFormFieldResolvable[renderIsolationModel] {
			return tabs.NewTabContainer[renderIsolationModel]("Tabs").Attributes(attrs)
		},
		"tab": func() field.IFormFieldResolvable[renderIsolationModel] {
			return tabs.NewTab[renderIsolationModel]("Tab").Attributes(attrs)
		},
		"wizard": func() field.IFormFieldResolvable[renderIsolationModel] {
			return wizard.NewWizard[renderIsolationModel]("Wizard").Attributes(attrs)
		},
		"wizard step": func() field.IFormFieldResolvable[renderIsolationModel] {
			return wizard.NewWizardStep[renderIsolationModel]("Step").Attributes(attrs)
		},
	} {
		t.Run(kind, func(t *testing.T) {
			var resolvable field.IFormFieldResolvable[renderIsolationModel]
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						t.Fatalf("defining the layout with Attributes panicked: %v", recovered)
					}
				}()
				resolvable = build()
			}()
			got := layoutAttributes(t, resolvable)
			if got["data-layout"] != "kept" {
				t.Fatalf("attributes = %v, want data-layout kept", got)
			}
		})
	}
}

// layoutAttributes resolves a layout for a request and returns its
// attributes.
func layoutAttributes(t *testing.T, resolvable field.IFormFieldResolvable[renderIsolationModel]) templ.Attributes {
	t.Helper()
	ctx := &ctxform.Field[renderIsolationModel]{}
	ctx.Request = httptest.NewRequest("GET", "/", nil)
	withAttributes, ok := resolvable.Resolve(ctx).(interface{ GetAttributes() templ.Attributes })
	if !ok {
		t.Fatalf("%T has no attributes", resolvable)
	}
	return withAttributes.GetAttributes()
}
