package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// SelfRegistrationHandlers serve the public routes of student self-registration (F135, ADR-0104) and the System Admin
// evidence. Bodies (password, recovery code, birth date, parent email, link token) are read into memory only: never
// logged, traced or audited; idempotency records hold the redacted results (no recovery code).
type SelfRegistrationHandlers struct {
	Register command.SelfRegistration
	Evidence command.SelfRegistrationEvidence
	Terms    query.RegistrationTerms
}

// selfRegNamespace keys the idempotency records of the public F135 operations (UUIDv5 of the device id or link token).
var selfRegNamespace = uuid.MustParse("0192f0a0-7b1c-7cde-8f00-0000000f1350")

// subjectFromBody derives the idempotency subject from one field of the body (device_id): the record of a replay is
// found only by the same device.
func subjectFromBody(field string) func(body []byte) (uuid.UUID, error) {
	return func(body []byte) (uuid.UUID, error) {
		var b map[string]json.RawMessage
		if err := json.Unmarshal(body, &b); err != nil {
			return uuid.Nil, problem.New(problem.BadRequest, "malformed JSON body")
		}
		var v string
		if err := json.Unmarshal(b[field], &v); err != nil || v == "" || len(v) > 128 {
			return uuid.Nil, problem.Invalid(field, problem.SubInvalid, "required")
		}
		return uuid.NewSHA1(selfRegNamespace, []byte(field+":"+v)), nil
	}
}

func selfRegOp(id, method, pattern string, idem httpx.IdempotencyMode, status int, subject string) httpx.Operation {
	o := httpx.Operation{ID: id, Module: "identity", Method: method, Pattern: pattern, Public: true, Tenant: httpx.TenantNone,
		Idempotency: idem, SuccessStatus: status}
	if idem != httpx.IdempotencyNone {
		o.PublicIdempotencySubject = subjectFromBody(subject)
	}
	return o
}

// SelfRegistrationOperations are the operations of F135 (public routes have no token and no X-Tenant-Id: the tenant is the
// common tenant, fixed by the server).
var SelfRegistrationOperations = map[string]httpx.Operation{
	"getRegistrationTerms":       selfRegOp("getRegistrationTerms", http.MethodGet, "/auth/game/registration-terms", httpx.IdempotencyNone, http.StatusOK, ""),
	"registerStudent":            selfRegOp("registerStudent", http.MethodPost, "/auth/game/register", httpx.IdempotencyRequired, http.StatusCreated, "device_id"),
	"recoverStudentPassword":     selfRegOp("recoverStudentPassword", http.MethodPost, "/auth/game/password:recover", httpx.IdempotencyRequired, http.StatusOK, "device_id"),
	"requestParentPasswordReset": selfRegOp("requestParentPasswordReset", http.MethodPost, "/auth/game/password:parent-link", httpx.IdempotencyNone, http.StatusAccepted, ""),
	"confirmParentEmail":         selfRegOp("confirmParentEmail", http.MethodPost, "/auth/parent/email:confirm", httpx.IdempotencyNone, http.StatusNoContent, ""),
	"resetPasswordByParentLink":  selfRegOp("resetPasswordByParentLink", http.MethodPost, "/auth/parent/password:reset", httpx.IdempotencyRequired, http.StatusOK, "device_id"),
	"getSelfRegistrationEvidence": {ID: "getSelfRegistrationEvidence", Module: "identity", Method: http.MethodGet,
		Pattern: "/admin/common-tenant/students/{student_id}/self-registration", Tenant: httpx.TenantRequired, SuccessStatus: http.StatusOK},
}

// RegisterSelfRegistration mounts the F135 operations.
func RegisterSelfRegistration(s *httpx.Server, h SelfRegistrationHandlers) error {
	routes := map[string]http.HandlerFunc{
		"getRegistrationTerms":        h.getRegistrationTerms,
		"registerStudent":             h.registerStudent,
		"recoverStudentPassword":      h.recoverStudentPassword,
		"requestParentPasswordReset":  h.requestParentPasswordReset,
		"confirmParentEmail":          h.confirmParentEmail,
		"resetPasswordByParentLink":   h.resetPasswordByParentLink,
		"getSelfRegistrationEvidence": h.getSelfRegistrationEvidence,
	}
	for id, fn := range routes {
		o, ok := SelfRegistrationOperations[id]
		if !ok {
			return errors.New("identity: no operation " + id)
		}
		if err := s.Handle(o, fn); err != nil {
			return err
		}
	}
	return nil
}

func noStore(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
}

func (h SelfRegistrationHandlers) getRegistrationTerms(w http.ResponseWriter, r *http.Request) {
	out, err := h.Terms.Get(r.Context(), r.Header.Get("Accept-Language"))
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Content-Language", out.Locale)
	writeJSON(w, http.StatusOK, out)
}

func (h SelfRegistrationHandlers) registerStudent(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Username      string    `json:"username"`
		Password      string    `json:"password"`
		GradeLevel    int       `json:"grade_level"`
		DateOfBirth   string    `json:"date_of_birth"`
		DeviceID      uuid.UUID `json:"device_id"`
		Platform      string    `json:"platform"`
		ClientVersion string    `json:"client_version"`
		ParentConsent struct {
			Accepted     bool   `json:"accepted"`
			TermsVersion string `json:"terms_version"`
		} `json:"parent_consent"`
		ParentEmail *string `json:"parent_email"`
	}
	if err := decode(r, &b); err != nil {
		fail(w, r, err)
		return
	}
	in := command.RegisterStudentInput{Username: b.Username, Password: []byte(b.Password), GradeLevel: b.GradeLevel, DateOfBirth: b.DateOfBirth,
		DeviceID: b.DeviceID, Platform: b.Platform, ClientVersion: b.ClientVersion, ConsentGiven: b.ParentConsent.Accepted,
		TermsVersion: b.ParentConsent.TermsVersion, ParentEmail: b.ParentEmail, Locale: r.Header.Get("Accept-Language"),
		IdempotencyKey: r.Header.Get("Idempotency-Key")}
	b.Password = ""
	out, err := h.Register.Register(r.Context(), in)
	if err != nil {
		gameFail(w, r, err)
		return
	}
	noStore(w)
	writeJSON(w, http.StatusCreated, out)
}

func (h SelfRegistrationHandlers) recoverStudentPassword(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Username     string    `json:"username"`
		RecoveryCode string    `json:"recovery_code"`
		NewPassword  string    `json:"new_password"`
		DeviceID     uuid.UUID `json:"device_id"`
	}
	if err := decode(r, &b); err != nil {
		fail(w, r, err)
		return
	}
	in := command.PasswordRecoveryInput{Username: b.Username, RecoveryCode: b.RecoveryCode, NewPassword: []byte(b.NewPassword), DeviceID: b.DeviceID}
	b.NewPassword, b.RecoveryCode = "", ""
	out, err := h.Register.Recover(r.Context(), in)
	if err != nil {
		gameFail(w, r, err)
		return
	}
	noStore(w)
	writeJSON(w, http.StatusOK, out)
}

func (h SelfRegistrationHandlers) requestParentPasswordReset(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Username string    `json:"username"`
		DeviceID uuid.UUID `json:"device_id"`
	}
	if err := decode(r, &b); err != nil {
		fail(w, r, err)
		return
	}
	if err := h.Register.RequestParentReset(r.Context(), b.Username, b.DeviceID); err != nil {
		gameFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (h SelfRegistrationHandlers) confirmParentEmail(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Token string `json:"token"`
	}
	if err := decode(r, &b); err != nil {
		fail(w, r, err)
		return
	}
	if err := h.Register.ConfirmParentEmail(r.Context(), b.Token); err != nil {
		gameFail(w, r, err)
		return
	}
	noStore(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h SelfRegistrationHandlers) resetPasswordByParentLink(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Token       string    `json:"token"`
		NewPassword string    `json:"new_password"`
		DeviceID    uuid.UUID `json:"device_id"`
	}
	if err := decode(r, &b); err != nil {
		fail(w, r, err)
		return
	}
	pw := []byte(b.NewPassword)
	b.NewPassword = ""
	out, err := h.Register.ResetByParentLink(r.Context(), b.Token, pw)
	if err != nil {
		gameFail(w, r, err)
		return
	}
	noStore(w)
	writeJSON(w, http.StatusOK, out)
}

func (h SelfRegistrationHandlers) getSelfRegistrationEvidence(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "student_id"))
	if err != nil {
		fail(w, r, problem.New(problem.NotFound, ""))
		return
	}
	tenant, _ := httpx.HeaderTenant(r.Context())
	out, err := h.Evidence.Handle(r.Context(), tenant, id)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
