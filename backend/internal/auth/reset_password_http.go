package auth

import (
	"errors"
	"log"
	"net/http"
)

// ResetAccountPassword accepts only authenticated administrators. The service
// rechecks the actor's current role and version inside the atomic user update.
func (a *HTTP) ResetAccountPassword(w http.ResponseWriter, r *http.Request) {
	actor, err := a.currentUser(r)
	if err != nil {
		writeError(w, 401, "Please log in")
		return
	}
	if actor.Role != "admin" || actor.MustChangePassword {
		writeError(w, 403, "You do not have permission")
		return
	}
	var p struct {
		UserID          string `json:"userId"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirmPassword"`
	}
	if !readJSON(w, r, &p) {
		return
	}
	if p.UserID == "" || len(p.UserID) > 100 {
		writeError(w, 400, "Select a school login account")
		return
	}
	if p.Password != p.ConfirmPassword {
		writeError(w, 400, "Passwords do not match")
		return
	}
	if err := ValidateNewPassword(p.Password); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	err = a.Auth.ResetStaffPassword(actor, p.UserID, p.Password)
	switch {
	case err == nil:
		writeJSON(w, 200, map[string]string{"message": "Password reset. User must change the temporary password at next login."})
	case errors.Is(err, ErrResetForbidden):
		writeError(w, 403, "Password reset is not permitted")
	case errors.Is(err, ErrNoAccount):
		writeError(w, 404, "Account not found")
	case errors.Is(err, ErrResetSamePassword):
		writeError(w, 400, err.Error())
	default:
		log.Printf("password reset storage: %v", err)
		writeError(w, 500, "Could not reset password")
	}
}
