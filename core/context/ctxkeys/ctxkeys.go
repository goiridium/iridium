package ctxkeys

import "net/http"

type contextKey string

const (
	Panel         contextKey = "ir-panel"
	PanelPath     contextKey = "ir-panelPath"
	User          contextKey = "ir-user"
	CSRF          contextKey = "ir-csrf"
	NonceKey      contextKey = "ir-nonce"
	AuthSessionId            = "ir-session"
	AnonSessionId            = "ir-anon-id"
)

func Get(r *http.Request, key contextKey) string {
	if v := r.Context().Value(key); v != nil {
		return v.(string)
	}
	return ""
}
