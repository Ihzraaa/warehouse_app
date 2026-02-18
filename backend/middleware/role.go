package middleware

import (
	"backend/utils"
	"net/http"
)

// RequireRole creates a middleware that checks if user has required role
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRole, ok := r.Context().Value("role").(string)
			if !ok {
				utils.RespondError(w, http.StatusForbidden, "Role not found in context")
				return
			}

			// Check if user has any of the required roles
			hasRole := false
			for _, role := range roles {
				if userRole == role {
					hasRole = true
					break
				}
			}

			if !hasRole {
				utils.RespondError(w, http.StatusForbidden, "Insufficient permissions")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireAdmin middleware - shorthand for admin-only access
func RequireAdmin(next http.Handler) http.Handler {
	return RequireRole("admin")(next)
}
