//go:build e2e

package e2e

import (
	"net/http"
	"testing"
)

// TestLogin_Success verifies the happy path still issues both tokens.
func TestLogin_Success(t *testing.T) {
	admin := adminToken(t)
	hosID := createHospital(t, admin)
	wardID := createWard(t, admin, hosID)
	user := createUser(t, admin, wardID)

	result := loginAs(t, user.Username, user.Password)
	if result.Token == "" || result.RefreshToken == "" {
		t.Fatalf("expected both tokens, got %+v", result)
	}
}

// TestLogin_WrongPasswordAndUnknownUser_SameGenericMessage checks that a
// wrong password and a nonexistent username are indistinguishable to the
// caller, which is what the dummy-hash timing-safety branch in
// authService.ValidateUser is there to preserve (message-wise, at least;
// exact timing is not asserted here since network jitter would make it
// flaky).
func TestLogin_WrongPasswordAndUnknownUser_SameGenericMessage(t *testing.T) {
	admin := adminToken(t)
	hosID := createHospital(t, admin)
	wardID := createWard(t, admin, hosID)
	user := createUser(t, admin, wardID)

	respWrongPass, envWrongPass := doJSON(t, http.MethodPost, "/login", map[string]string{
		"username": user.Username,
		"password": "wrong-password-1234", // must stay <=20 chars (LoginRequest validate:"max=20")
	}, "")
	respUnknownUser, envUnknownUser := doJSON(t, http.MethodPost, "/login", map[string]string{
		"username": e2eName("nonexistent"),
		"password": "whatever-password",
	}, "")

	if respWrongPass.StatusCode != http.StatusUnauthorized {
		t.Errorf("wrong password: status = %d, want 401", respWrongPass.StatusCode)
	}
	if respUnknownUser.StatusCode != http.StatusUnauthorized {
		t.Errorf("unknown user: status = %d, want 401", respUnknownUser.StatusCode)
	}
	if envWrongPass.Message != envUnknownUser.Message {
		t.Errorf("messages differ (%q vs %q); an attacker could use this to enumerate usernames",
			envWrongPass.Message, envUnknownUser.Message)
	}
}
