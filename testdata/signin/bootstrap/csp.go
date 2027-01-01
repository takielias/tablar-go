package bootstrap

import (
	"crypto/rand"
	"fmt"

	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// strictCSP allows only the files of the app and scripts with its nonce.
func strictCSP(r *web.Request, next web.Next) *web.Response {
	nonce := rand.Text()
	policy := "default-src 'none'; connect-src 'self'; font-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'; " +
		"img-src 'self' data:; style-src 'self'; script-src 'nonce-%s'"

	return next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce))).
		WithHeader("Content-Security-Policy", fmt.Sprintf(policy, nonce))
}
