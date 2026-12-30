package fields

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/field/attributes"
	"github.com/goiridium/iridium/core/field/fields/nested"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/internal/registry"
	routes2 "github.com/goiridium/iridium/network/routes"
)

func RegisterFileUploadResolvers[T core.Model]() {
	registerFileUploadResolvers[T]()
}

func registerFileUploadResolvers[T core.Model]() {
	registerFileUploadResolversFor[T]()
}

// registerFileUploadResolversFor registers the resolvers of an upload field
// whose value is Val: a string for one file, a []string with Multiple.
func registerFileUploadResolversFor[T core.Model]() {
	registerComponentResolverOnce[*FileUploadResolvable[T]](func() {
		registerComponentResolverOnce[*nested.FileUploadConfigResolvable[T]](nested.RegisterFileUploadConfigResolvers[T])
		registerFileUploadResolver[T]()
	})
}

func registerFileUploadResolver[T core.Model]() {
	registry.RegisterContextResolver[*FileUploadResolvable[T], *FileUploadConcrete, *ctxform.Field[T]](
		resolvers.FileUploadResolver,
		func(ctx *ctxform.Field[T], v *FileUploadResolvable[T]) (*FileUploadConcrete, error) {
			slug, _ := v.SlugResolver(ctx)
			slug = ctx.PanelPath() + slug + routes2.FormFileUploadRoute

			fup := &FileUploadConcrete{
				BaseFormFieldConcrete:    v.BaseFormFieldResolvable.Resolve(ctx),
				PathStr:                  v.PathStr.Get(ctx),
				UploadEndpointStr:        slug,
				FileUploadConfigConcrete: v.FileUploadConfigResolvable.Resolve(ctx),
				DraggableBool:            v.DraggableBool.Get(ctx),
				MaxParallelUploadsInt:    v.MaxParallelUploadsInt.Get(ctx),
				CaptureBool:              v.CaptureBool.Get(ctx),
				CaptureModeStr:           v.CaptureModeStr.Get(ctx),
				DeletableBool:            v.DeletableBool.Get(ctx),
				Driver:                   v.GetFilePondDriver(ctx),
				FileRulesArr:             v.RulesArr,
			}
			if visibility := v.VisibilityFn; visibility != nil {
				fup.visibleFn = func(fileUID string) bool { return visibility(ctx, fileUID) }
			}
			// The field's own rules (Required, Rules, ValidateFn) check the
			// referenced files like any other field's value; the upload route
			// checks each new file with the file rules.
			fup.BaseFormFieldConcrete.Validate(ctx, fup.ValueArr, v.UserDefinedRules.GetRules(), fup.GenerateImplicitRules())
			if !fup.DisabledBool && !fup.ReadOnlyBool {
				var err error
				fup.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(fup.BaseFormFieldConcrete, ctx)
				if err != nil {
					return nil, err
				}
				if fup.LiveBool {
					fup.AttributesMap["hx-trigger"] = "iridium:file-upload-complete"
				}
			}

			// Only the files this field's value references. The storage
			// directory is shared by every record, so listing it wholesale
			// would show other records' (and other users') uploads.
			if !onlyChecked(ctx) {
				stored, err := files.StoredFiles(ctxrules.Context(ctx), fup.Driver, fup.PathStr, fup.GetValue()...)
				if err != nil {
					return nil, err
				}
				fup.InitialFiles = referencedFiles(stored, fup.GetValue())
			}
			return fup, nil
		},
	)
}
