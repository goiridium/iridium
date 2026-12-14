package widget

import (
	"strings"

	"net/http"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

// WidgetResolvable holds what every widget shares: its slug, label, hidden
// flag and grid span. Each widget type embeds it and gets its builders
// (Label, Hidden, Visible, Span and their Fn variants) generated onto its own
// type, so chains keep the widget's type.
type WidgetResolvable[Context ctxbase.CustomContext] struct {
	Slug          string
	LabelStr      tools.Resolvable[Context, string]
	HiddenBool    tools.Resolvable[Context, bool]
	ColumnSpanMap tools.Resolvable[Context, map[string]int]
}

// NewWidget builds a widget at slug, which starts with "/" (one is
// added): a page puts its widgets' slugs after its own route.
func NewWidget[Context ctxbase.CustomContext](slug string) *WidgetResolvable[Context] {
	RegisterWidgetResolversWithContext[Context]()
	if !strings.HasPrefix(slug, "/") {
		slug = "/" + slug
	}
	return &WidgetResolvable[Context]{
		Slug: slug,
	}
}

func (rw *WidgetResolvable[Context]) GetSlug() string {
	return rw.Slug
}

// GetLabel resolves the widget's label for the given context.
func (rw *WidgetResolvable[Context]) GetLabel(ctx Context) string {
	return rw.LabelStr.Get(ctx)
}

// IsHidden resolves whether the widget is hidden for the given context.
func (rw *WidgetResolvable[Context]) IsHidden(ctx Context) bool {
	return rw.HiddenBool.Get(ctx)
}

// HiddenFor reports whether the widget is hidden for this request. It reads
// only the widget's own settings, never its content, so a page can refuse a
// hidden widget's routes before they reach its data. A widget whose context
// cannot be built for the request counts as hidden, and so does one whose
// HiddenFn failed the request (see callbackerr): the visible it left is
// only a zero value.
func (rw *WidgetResolvable[Context]) HiddenFor(w http.ResponseWriter, r *http.Request) bool {
	ctx, err := registry.ResolveContextFromRequest[*WidgetResolvable[Context], Context](resolvers.WidgetResolver, w, r, rw)
	if err != nil {
		logger.Error("widget %q: cannot check whether it is hidden: %v", rw.Slug, err)
		return true
	}
	hidden := rw.IsHidden(ctx)
	return hidden || tools.CallbackSkipped(ctx)
}

// GetColumnSpan resolves the per-breakpoint column span for the widget.
func (rw *WidgetResolvable[Context]) GetColumnSpan(ctx Context) map[string]int {
	return rw.ColumnSpanMap.Get(ctx)
}

// SetSlug replaces the widget's slug. Widget types that own additional route
// slugs (table, form) override this to keep those in sync.
func (rw *WidgetResolvable[Context]) SetSlug(slug string) {
	rw.Slug = slug
}

func (rw *WidgetResolvable[Context]) Resolve(ctx Context) *WidgetConcrete {
	return registry.MustResolveConcreteWithContext[*WidgetResolvable[Context], *WidgetConcrete, Context](
		ctx, resolvers.WidgetResolver, rw,
	)
}
