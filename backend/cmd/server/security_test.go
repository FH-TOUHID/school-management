package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecurityResponseHeaders(t *testing.T) {
	h := corsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }), "http://localhost:5173")
	for _, method := range []string{"GET", "OPTIONS", "POST"} {
		r := httptest.NewRequest(method, "/api/health", nil)
		r.Header.Set("Origin", "http://localhost:5173")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		for key, val := range map[string]string{"Cache-Control": "no-store", "X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Referrer-Policy": "no-referrer"} {
			if w.Header().Get(key) != val {
				t.Errorf("%s missing %s", method, key)
			}
		}
	}
}
func TestCORSAndWriteProtection(t *testing.T) {
	const allowed = "http://localhost:5173"
	for _, tc := range []struct {
		method, origin, header string
		status                 int
		called                 bool
	}{
		{"OPTIONS", allowed, "", 204, false}, {"OPTIONS", "http://localhost:5174", "", 403, false}, {"POST", allowed, "XMLHttpRequest", 200, true}, {"POST", allowed, "", 403, false}, {"POST", "https://other.invalid", "XMLHttpRequest", 403, false}, {"POST", "", "XMLHttpRequest", 200, true}, {"GET", allowed, "", 200, true},
	} {
		called := false
		h := corsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(200) }), allowed)
		r := httptest.NewRequest(tc.method, "/api/auth/login", nil)
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-Requested-With", tc.header)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status || called != tc.called {
			t.Errorf("%+v: got %d called %v", tc, w.Code, called)
		}
		if tc.origin == allowed && w.Header().Get("Access-Control-Allow-Origin") != allowed {
			t.Error("missing allowed origin")
		}
		if tc.origin != allowed && w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Error("unexpected allowed origin")
		}
	}
}
