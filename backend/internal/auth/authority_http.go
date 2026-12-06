package auth

import (
	"errors"
	"log"
	"net"
	"net/http"
	"sync"
)

func (a *HTTP) RegisterAuthorityRoutes(mux *http.ServeMux, schoolLock *sync.Mutex) {
	mux.HandleFunc("GET /api/authority/status", a.authorityStatus)
	mux.HandleFunc("POST /api/authority/setup", a.authorityWrite("setup", schoolLock))
	mux.HandleFunc("POST /api/authority/recover", a.authorityWrite("recover", schoolLock))
	mux.HandleFunc("GET /api/authority/overview", a.RequireRoles(AuthorityRole)(a.authorityOverview))
	mux.HandleFunc("POST /api/authority/manage", a.RequireRoles(AuthorityRole)(a.authorityWrite("manage", schoolLock)))
}
func (a *HTTP) authorityStatus(w http.ResponseWriter, r *http.Request) {
	a.authorityMu.Lock()
	defer a.authorityMu.Unlock()
	ready, e := a.Auth.AuthorityInitialized()
	if e != nil {
		writeError(w, 500, "Authority state unavailable")
		return
	}
	writeJSON(w, 200, map[string]bool{"initialized": ready, "setupAvailable": !ready && validAuthorityKey(a.AuthoritySetupKey)})
}
func (a *HTTP) authorityOverview(w http.ResponseWriter, r *http.Request) {
	u, e := a.currentUser(r)
	if e != nil {
		writeError(w, 401, "Please log in")
		return
	}
	v, e := a.Auth.AuthorityOverview(u)
	if e != nil {
		authorityError(w, e)
		return
	}
	writeJSON(w, 200, v)
}
func authorityError(w http.ResponseWriter, e error) {
	switch {
	case errors.Is(e, ErrAuthorityDenied):
		writeError(w, 403, "Authority verification failed")
	case errors.Is(e, ErrAuthorityConflict):
		writeError(w, 409, e.Error())
	case errors.Is(e, ErrLoginExists):
		writeError(w, 409, "Login ID already exists")
	case errors.Is(e, ErrAuthorityInput):
		writeError(w, 400, e.Error())
	default:
		log.Printf("authority storage failure: %v", e)
		writeError(w, 500, "Authority operation unavailable")
	}
}
func (a *HTTP) authorityWrite(kind string, schoolLock *sync.Mutex) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// A production deployment must terminate TLS at a trusted proxy, bind the Go
		// server to loopback/private transport, and configure SecureCookies=true.
		if r.TLS == nil && !net.ParseIP(remoteIP(r)).IsLoopback() {
			writeError(w, 403, "HTTPS required")
			return
		}
		if r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
			writeError(w, 403, "Invalid request")
			return
		}
		// Serialize verification and count failures both per client and globally.
		a.authorityMu.Lock()
		defer a.authorityMu.Unlock()
		client := "authority:" + kind + ":" + remoteIP(r)
		global := "authority:" + kind + ":global"
		if a.limited(client) || a.limited(global) {
			writeError(w, 429, "Too many authority attempts. Try again later.")
			return
		}
		var p AuthorityInput
		if !readJSON(w, r, &p) {
			return
		}
		allowed := kind == "setup" && p.Action == "setup" || kind == "recover" && (p.Action == "recover-reset" || p.Action == "recover-replace") || kind == "manage" && (p.Action == "create-admin" || p.Action == "replace-admin" || p.Action == "reset-admin" || p.Action == "rotate-key")
		if !allowed {
			writeError(w, 400, "Invalid authority action")
			return
		}
		var actor User
		if kind == "manage" {
			u, e := a.currentUser(r)
			if e != nil {
				writeError(w, 401, "Please log in")
				return
			}
			actor = u
		}
		// Serialize admin changes with existing academic operations, using the same lock order.
		if schoolLock != nil {
			schoolLock.Lock()
			defer schoolLock.Unlock()
		}
		e := a.Auth.ChangeAuthority(actor, a.AuthoritySetupKey, p)
		if e != nil {
			if errors.Is(e, ErrAuthorityDenied) {
				a.markFailure(client)
				a.markFailure(global)
			}
			authorityError(w, e)
			return
		}
		a.clearFailures(client)
		if kind == "setup" {
			a.AuthoritySetupKey = ""
		}
		// Do not clear the global failure budget on a single successful operation.
		if kind == "recover" || p.Action == "rotate-key" {
			a.clearCookie(w)
		}
		writeJSON(w, 200, map[string]string{"message": "Authority operation completed. Existing school records preserved."})
	}
}
