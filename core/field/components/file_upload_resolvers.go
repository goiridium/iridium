package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/components/nested"
	routes2 "github.com/iridiumgo/iridium/network/routes"
)

func RegisterFileUploadResolvers[T core.Model]() {
	nested.RegisterFileUploadConfigResolvers[T]()
	bootstrap.RegisterContextResolver[*FileUploadResolvable[T], *FileUploadConcrete, *context.FieldContext[T]](
		resolvers.FileUploadResolver,
		func(ctx *context.FieldContext[T], v *FileUploadResolvable[T]) (*FileUploadConcrete, error) {
			slug, _ := v.SlugResolver(ctx.Request)
			slug = ctx.GetPanelPath() + slug + routes2.FormFileUploadRoute
			return &FileUploadConcrete{
				BaseFormFieldConcrete:    v.BaseFormFieldResolvable.Resolve(ctx),
				UploadEndpointStr:        slug,
				FileUploadConfigConcrete: v.FileUploadConfigResolvable.Resolve(ctx),
				DraggableBool:            v.DraggableBool.Get(ctx),
				CaptureBool:              v.CaptureBool.Get(ctx),
			}, nil
		},
	)
}
