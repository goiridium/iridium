package ctxkeys

import "net/http"

type Key string

const (
	Panel     Key = "ir-panel"
	PanelPath Key = "ir-panelPath"
	User      Key = "ir-user"
	CSRF      Key = "ir-csrf"
	NonceKey      = "ir-nonce"
)

func Get(r *http.Request, key Key) string {
	if v := r.Context().Value(key); v != nil {
		return v.(string)
	}
	return ""
}
