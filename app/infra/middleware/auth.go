package middleware

import (
	"context"
	"net/http"
	"slices"

	"github.com/akifkadioglu/starter/app/shared"
	"github.com/akifkadioglu/starter/app/shared/permissions"
	"github.com/go-chi/jwtauth/v5"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

func AuthOnly(tokenTypes ...shared.TokenType) func(http.Handler) http.Handler {
	return authMiddleware([]permissions.Perm{}, tokenTypes...)
}

func AuthWithPermission(permission []permissions.Perm, tokenTypes ...shared.TokenType) func(http.Handler) http.Handler {
	return authMiddleware(permission, tokenTypes...)
}

func authMiddleware(permission []permissions.Perm, tokenTypes ...shared.TokenType) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var (
				token jwt.Token
				err   error
			)

			for _, t := range tokenTypes {
				token, err = jwtauth.VerifyRequest(
					shared.TokenAuth(t),
					r,
					jwtauth.TokenFromHeader,
					jwtauth.TokenFromCookie,
					jwtauth.TokenFromQuery,
				)
				if t == shared.TokenUser && len(permission) > 0 {
					userPerms := userPermissions(r.Context())
					ok := true
					for _, rp := range permission {
						if !slices.Contains(userPerms, string(rp)) {
							ok = false
							break
						}
					}
					if !ok {
						continue
					}
				}

				if err == nil {
					ctx := jwtauth.NewContext(r.Context(), token, err)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
			}

			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		})
	}
}

func userPermissions(ctx context.Context) []string {
	return []string{}
}
