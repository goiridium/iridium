package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	field2 "github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/nested"
	routes2 "github.com/iridiumgo/iridium/network/routes"
)

func RegisterFileUploadResolvers[T core.Model]() {
	nested.RegisterFileUploadConfigResolvers[T]()
	bootstrap.RegisterContextResolver[*FileUploadResolvable[T, string], *FileUploadConcrete, *ctxPage.Field[T]](
		resolvers.FileUploadResolver,
		func(ctx *ctxPage.Field[T], v *FileUploadResolvable[T, string]) (*FileUploadConcrete, error) {
			slug, _ := v.SlugResolver(ctx)
			slug = ctx.GetPanelPath() + slug + routes2.FormFileUploadRoute

			fup := &FileUploadConcrete{
				BaseFormFieldConcrete:    v.BaseFormFieldResolvable.Resolve(ctx),
				PathStr:                  v.PathStr.Get(ctx),
				UploadEndpointStr:        slug,
				FileUploadConfigConcrete: v.FileUploadConfigResolvable.Resolve(ctx),
				DraggableBool:            v.DraggableBool.Get(ctx),
				CaptureBool:              v.CaptureBool.Get(ctx),
				Driver:                   v.GetFilePondDriver(),
			}
			fup.FailedValidationBool, fup.ValidationMessageArr = field2.RunFieldValidation(ctx, fup.ValueArr, v.UserDefinedRules.GetRuleList(), fup.GenerateImplicitRules())

			// Mutate the current value of the form field to be the actual disk path
			if len(fup.ValueArr) > 0 && fup.ValueArr[0] != "" {
				fullPath, _, err := v.GetFilePondDriver().FindFilePathByUUID(fup.ValueArr[0], fup.PathStr)
				// Could not convert UUID to full path
				if err != nil {
					return nil, err
				}
				fup.ValueArr[0] = fullPath
			}

			// get inital files data
			data, err := v.GetFilePondDriver().ListStorageFiles(fup.PathStr)
			if err != nil {
				return nil, err
			}
			fup.InitialFiles = data
			return fup, nil
		},
	)
}
