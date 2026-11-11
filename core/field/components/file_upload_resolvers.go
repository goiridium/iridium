package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/field/components/nested"
	"github.com/iridiumgo/iridium/core/types"
	routes2 "github.com/iridiumgo/iridium/network/routes"
)

func RegisterFileUploadResolvers[T core.Model]() {
	registerFileUploadResolvers[T]()
}

func registerFileUploadResolvers[T core.Model]() {
	registerFileUploadResolversFor[T, string]()
}

// registerFileUploadResolversFor registers the resolvers of an upload field
// whose value is Val: a string for one file, a []string with Multiple.
func registerFileUploadResolversFor[T core.Model, Val types.Value]() {
	registerComponentResolverOnce[*FileUploadResolvable[T, Val]](func() {
		registerComponentResolverOnce[*nested.FileUploadConfigResolvable[T]](nested.RegisterFileUploadConfigResolvers[T])
		registerFileUploadResolver[T, Val]()
	})
}

func registerFileUploadResolver[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*FileUploadResolvable[T, Val], *FileUploadConcrete, *ctxForm.Field[T]](
		resolvers.FileUploadResolver,
		func(ctx *ctxForm.Field[T], v *FileUploadResolvable[T, Val]) (*FileUploadConcrete, error) {
			slug, _ := v.SlugResolver(ctx)
			slug = ctx.GetPanelPath() + slug + routes2.FormFileUploadRoute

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
				Driver:                   v.GetFilePondDriver(),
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
			stored, err := v.GetFilePondDriver().ListStorageFiles(fup.PathStr)
			if err != nil {
				return nil, err
			}
			fup.InitialFiles = referencedFiles(stored, fup.GetValue())
			return fup, nil
		},
	)
}
