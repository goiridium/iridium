package tabs

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
)

func RegisterTabResolvers[T any]() {
	bootstrap.RegisterContextResolver[*TabResolvable[T], *TabConcrete, *context.FieldContext[T]](
		resolvers.TabResolver, func(ctx *context.FieldContext[T], v *TabResolvable[T]) (*TabConcrete, error) {
			var fields []field.IFormField

			for _, f := range v.SchemaArr.Get(ctx) {
				fields = append(fields, f.Resolve(ctx))
			}

			return &TabConcrete{
				KeyStr:         v.KeyStr,
				TitleStr:       v.TitleStr.Get(ctx),
				SchemaArr:      fields,
				AttributesMap:  v.AttributesMap.Get(ctx),
				PrefixIconObj:  v.PrefixIconObj.Get(ctx),
				PostfixIconObj: v.PostfixIconObj.Get(ctx),
				PrefixTextStr:  v.PrefixTextStr.Get(ctx),
				PostfixTextStr: v.PostfixTextStr.Get(ctx),
				DisabledBool:   v.DisabledBool.Get(ctx),
			}, nil
		},
	)
}
