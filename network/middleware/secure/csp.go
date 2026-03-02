package secure

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

func CSP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce := newNonce()
		ctx := context.WithValue(r.Context(), ctxkeys.NonceKey, nonce)
		r = r.WithContext(ctx)

		w.Header().Set("Content-Security-Policy", fmt.Sprintf(
			`default-src 'self'; 
				script-src 'nonce-%s' 'strict-dynamic' 'unsafe-inline' https: http:; 
				connect-src 'self'; 
				style-src 'self' 'unsafe-inline'; 
				img-src 'self' data:; 
				base-uri 'self'; 
				form-action 'self';`,
			nonce,
		))
		next.ServeHTTP(w, r)
	})
}

func newNonce() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}
