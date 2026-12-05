package school

import (
	"errors"
	"example.com/school-management/backend/internal/auth"
	"net/http"
)

// DeleteLoginAccount deliberately refuses linked accounts: unlink explicitly first.
// This avoids modifying the school snapshot and preserves all academic data.
func (h HTTP) DeleteLoginAccount(w http.ResponseWriter, r *http.Request) {
	defer h.lock()()
	u, ok := h.operationUser(w, r)
	if !ok {
		return
	}
	if u.Role != "admin" {
		fail(w, 403, "Only administrators can delete login accounts")
		return
	}
	id := r.PathValue("id")
	if !validID(id) {
		fail(w, 400, "Invalid account ID")
		return
	}
	s, e := h.read()
	if e != nil {
		fail(w, 500, "Could not read school records")
		return
	}
	if s.Links[id] != "" {
		fail(w, 409, "Unlink the school profile before deleting this login account")
		return
	}
	e = h.Auth.DeleteSchoolLogin(id)
	switch {
	case errors.Is(e, auth.ErrProtectedAccount):
		fail(w, 403, e.Error())
	case errors.Is(e, auth.ErrNoAccount):
		fail(w, 404, "Account not found")
	case e != nil:
		fail(w, 500, "Could not delete account; refresh and retry")
	default:
		send(w, 200, map[string]string{"message": "Login account deleted"})
	}
}
