package main

import "net/http"

func corsMiddleware(next http.Handler, allowedOrigin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// All API responses, including errors and preflights, are non-cacheable.
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		origin := r.Header.Get("Origin")
		w.Header().Add("Vary", "Origin")
		if origin == allowedOrigin {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Requested-With")
		}
		if r.Method == http.MethodOptions {
			if origin != allowedOrigin {
				http.Error(w, "Origin not allowed", 403)
				return
			}
			w.WriteHeader(204)
			return
		}
		// SameSite + a custom header and Origin checking protect cookie-based JSON writes.
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if origin != "" && origin != allowedOrigin {
				http.Error(w, "Origin not allowed", 403)
				return
			}
			if r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
				http.Error(w, "Missing X-Requested-With header", 403)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
