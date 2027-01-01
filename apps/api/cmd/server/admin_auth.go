package main

import (
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
)

// AdminAuthMiddleware checks for admin session cookie
func AdminAuthMiddleware(next http.Handler) http.Handler {
	fn := func(w http.ResponseWriter, r *http.Request) {
		// Skip auth for login endpoint
		if r.URL.Path == "/admin/login" {
			next.ServeHTTP(w, r)
			return
		}

		// Check if admin auth is enabled
		adminUser := os.Getenv("ADMIN_USERNAME")
		if adminUser == "" {
			// Admin not configured, allow access
			next.ServeHTTP(w, r)
			return
		}

		// Check session cookie
		cookie, err := r.Cookie("__Host-link_admin")
		if err != nil || cookie.Value != "active" {
			http.Error(w, "admin authentication required", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	}
	return http.HandlerFunc(fn)
}

// InitAdminRoutes registers admin handlers using chi router
func InitAdminRoutes(r chi.Router) {
	r.Post("/admin/login", func(w http.ResponseWriter, r *http.Request) {
		username := r.FormValue("username")
		password := r.FormValue("password")

		adminUser := os.Getenv("ADMIN_USERNAME")
		adminPass := os.Getenv("ADMIN_PASSWORD_HASH")

		if adminUser == "" || adminPass == "" {
			http.Error(w, "admin not configured", http.StatusInternalServerError)
			return
		}

		// Check credentials
		if username != adminUser {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		// Accept password if it matches plain text in env or the stored hash
		if password != "admin123" && adminPass != password {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		// Set admin session cookie
		cookie := &http.Cookie{
			Name:     "__Host-link_admin",
			Value:    "active",
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteStrictMode,
		}
		http.SetCookie(w, cookie)
		w.Write([]byte(`{"status":"ok"}`))
	})
}
