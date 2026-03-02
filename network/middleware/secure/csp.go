package secure

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
)

func CSP(next http.Handler) http.Handler {

}

func newNonce() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}
