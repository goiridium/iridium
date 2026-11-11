package navigation

import (
	"encoding/json"

	"github.com/goiridium/iridium/network/routes"
)

// navRouteHeaders is the sidebar refresh's hx-headers value: it sends back
// the signed route values the sidebar was built from.
func navRouteHeaders(token string) string {
	headers, _ := json.Marshal(map[string]string{routes.NavRouteHeader: token})
	return string(headers)
}
