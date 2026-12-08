package auth

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Lc9real/Taketori/internal/identity"
	"github.com/Lc9real/Taketori/internal/user"
)

func Middleware(users *user.Repository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")

			parts := strings.SplitN(header, " ", 2)

			if len(parts) != 2 ||
				!strings.EqualFold(parts[0], "Bearer") ||
				strings.TrimSpace(parts[1]) == "" {
				writeUnauthorized(w)
				return
			}

			token := strings.TrimSpace(parts[1])

			tokenHash := HashToken(token)

			foundUser, err := users.GetByToken(
				r.Context(),
				tokenHash,
			)
			if err != nil {
				writeUnauthorized(w)
				return
			}

			userContext := identity.UserContext{
				Id:        foundUser.Id,
				Roles:     foundUser.Roles,
				TokenHash: tokenHash,
			}

			ctx := identity.WithUser(r.Context(), userContext)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": "unauthorized",
	})
}
