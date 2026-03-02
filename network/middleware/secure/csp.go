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

		w.Header().Set("Content-Security-Policy", fmt.Sprintf(`
			default-src 'self';
			script-src 'nonce-%s' 'strict-dynamic';
			connect-src 'self';
			style-src 'self' 'unsafe-inline';
			img-src 'self' data:;
			font-src 'self';
			base-uri 'self';
			form-action 'self';
			frame-ancestors 'self';
			object-src 'none';
			require-trusted-types-for 'script';
		`, nonce)) // may need to remove require-trusted-types-for
		next.ServeHTTP(w, r)
	})
}

func newNonce() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.StdEncoding.EncodeToString(b)
}
