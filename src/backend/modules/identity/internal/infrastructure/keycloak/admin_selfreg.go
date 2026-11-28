package keycloak

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
)

// Admin API call of student self-registration (F135, ADR-0104): the user is created with its password in one request,
// so Keycloak validates the realm password policy inside the creation and rolls it back on a refusal (nothing is left
// in the realm, F135-AC-07). Never retried (not idempotent). The password never appears in an intermediate string.

var _ port.KeycloakSelfRegistration = (*Admin)(nil)

// CreateUserWithPassword creates an enabled local user with a permanent password (temporary = false). 409 →
// ErrKCConflict (username taken), 400 → ErrKCPasswordPolicy.
func (a *Admin) CreateUserWithPassword(ctx context.Context, u port.KCNewUser, password []byte) (string, error) {
	rep, err := json.Marshal(userRep{Username: u.Username, Enabled: u.Enabled, FirstName: u.FirstName, Attributes: u.Attributes})
	if err != nil {
		return "", err
	}
	// {...rep, "credentials":[{"type":"password","temporary":false,"value":"…"}]}
	payload := append(rep[:len(rep)-1:len(rep)-1], []byte(`,"credentials":[{"type":"password","temporary":false,"value":`)...)
	payload = appendJSONString(payload, password)
	payload = append(payload, []byte(`}]}`)...)
	defer clear(payload)
	res, err := a.callRaw(ctx, "create_user_with_password", http.MethodPost, "/users", payload, false)
	if err != nil {
		return "", err
	}
	switch res.status {
	case http.StatusCreated:
		return idFromLocation(res.location)
	case http.StatusConflict:
		return "", port.ErrKCConflict
	case http.StatusBadRequest:
		return "", port.ErrKCPasswordPolicy
	default:
		return "", fmt.Errorf("keycloak create_user_with_password: status %d: %w", res.status, statusErr(res.status))
	}
}

// UserAttribute returns the first value of a user attribute ("" when absent): the resume of a compensated
// self-registration reads the eduworld_user_id it set (F135-AC-05). Idempotent GET, retried.
func (a *Admin) UserAttribute(ctx context.Context, userID, name string) (string, error) {
	var u userRep
	if _, err := a.call(ctx, "get_user", http.MethodGet, "/users/"+url.PathEscape(userID), nil, &u, true); err != nil {
		return "", err
	}
	if v := u.Attributes[name]; len(v) > 0 {
		return v[0], nil
	}
	return "", nil
}
