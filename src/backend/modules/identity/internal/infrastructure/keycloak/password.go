package keycloak

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
)

// kcErrPasswordHistory is the error of Keycloak's passwordHistory policy: the value equals the current password or one of
// the previous ones kept by the realm.
const kcErrPasswordHistory = "invalidPasswordHistoryMessage"

// putPassword is the PUT reset-password of SetPassword (resetStudentPassword, common tenant students) and ResetPassword
// (portal): idempotent, retried on network errors, 429 and 5xx, and serialised per Keycloak user in this process, because
// two credential updates of one user in flight make Keycloak fail with "Batch update returned unexpected row count".
//
// A Keycloak 5xx (or a lost answer) can come after the credential was stored; the retry of the same value is then refused
// with 400 invalidPasswordHistoryMessage (the history includes the current password). Only in that case — an earlier
// attempt of this very call had no definite answer — the refusal proves the value is already set and the call succeeds.
// Any other 400 is the realm policy (port.ErrKCPasswordPolicy), never a transient error. The payload and the password
// are never logged nor put in an error.
func (a *Admin) putPassword(ctx context.Context, op, userID string, payload []byte) error {
	unlock := a.lockUser(userID)
	defer unlock()
	res, err := a.callRaw(ctx, op, http.MethodPut, "/users/"+url.PathEscape(userID)+"/reset-password", payload, true)
	if err != nil {
		return err
	}
	switch {
	case res.status < 300:
		return nil
	case res.status == http.StatusBadRequest && res.afterAmbiguous && kcError(res.body) == kcErrPasswordHistory:
		slog.InfoContext(ctx, "keycloak: password stored by an earlier attempt of the same call", "op", op)
		return nil
	case res.status == http.StatusBadRequest:
		return port.ErrKCPasswordPolicy
	default:
		return fmt.Errorf("keycloak %s: status %d: %w", op, res.status, statusErr(res.status))
	}
}

// lockUser locks the stripe of userID (64 stripes: bounded memory, unrelated users rarely wait on each other).
func (a *Admin) lockUser(userID string) (unlock func()) {
	h := fnv.New32a()
	_, _ = h.Write([]byte(userID))
	m := &a.pwLocks[h.Sum32()%uint32(len(a.pwLocks))]
	m.Lock()
	return m.Unlock
}

// kcError is the "error" field of a Keycloak error body ("" when absent).
func kcError(body []byte) string {
	var e struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(body, &e)
	return e.Error
}
