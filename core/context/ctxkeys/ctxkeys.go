package ctxkeys

const (
	Panel         = "ir-panel"
	PanelPath     = "ir-panelPath"
	User          = "ir-user"
	Locale        = "ir-locale"
	CSRF          = "ir-csrf"
	NonceKey      = "ir-nonce"
	AuthSessionID = "ir-session"
	AnonSessionID = "ir-anon-id"
	FormBindingID = "ir-form-binding-id"

	// FEIDOverride lets a host (e.g. the layout manager) render the SAME table or
	// form definition multiple times on one page, each with a distinct front-end
	// id. When present in the request context, FEIDable.ResolveFEID uses it
	// instead of the definition's own FEID, so duplicated components get unique
	// DOM ids, URL namespaces, and SSE targets and stop trampling each other. The
	// client echoes the effective FEID back on its data requests (the "feid"
	// param), which ResolveFEID reads first — keeping the override stable across
	// refreshes without mutating shared definition state.
	FEIDOverride = "ir-feid-override"

	// FEIDResolved carries the already-resolved front-end id for the current
	// render, stashed by the form resolver after it runs ResolveFEID once. The
	// form's per-field live routes are generated mid-lifecycle (before the
	// concrete instance exists), so they read this to echo the SAME effective id
	// the form was rendered with — otherwise a live update would re-resolve to a
	// bare host override and drop the grouping prefix, changing the form's DOM id
	// out from under SSE/self-sync. Highest precedence in attribute.liveFEID.
	FEIDResolved = "ir-feid-resolved"
)
