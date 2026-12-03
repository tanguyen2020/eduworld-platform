package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// IntegrityCommands are the F142 write use cases (command.Integrity).
type IntegrityCommands interface {
	CreateReview(ctx context.Context, matchID uuid.UUID, note string) (command.ReviewView, error)
	DismissReview(ctx context.Context, id uuid.UUID, note string) (command.ReviewView, error)
	CreateVoid(ctx context.Context, in command.VoidInput) (command.VoidView, error)
	ApproveVoid(ctx context.Context, id uuid.UUID) (command.VoidView, error)
	RejectVoid(ctx context.Context, id uuid.UUID, note string) (command.VoidView, error)
}

// IntegrityQueries are the F142 read use cases (query.Integrity).
type IntegrityQueries interface {
	ListReviews(ctx context.Context, in query.ReviewsInput) (query.IntegrityPage[query.ReviewSummary], error)
	GetReview(ctx context.Context, id uuid.UUID) (query.ReviewDetail, error)
	ListVoids(ctx context.Context, in query.VoidsInput) (query.IntegrityPage[query.VoidOut], error)
	GetVoid(ctx context.Context, id uuid.UUID) (query.VoidOut, error)
}

// IntegrityHandlers serve the F142 operations of the Game Operations Console (/game-admin/integrity-reviews,
// /game-admin/match-voids): internal gateway only, portal staff with a platform role (route guards, ADR-0027, ADR-0094);
// the permission (competition.integrity.read, competition.match.void) and the platform role are checked again in each
// use case (R7, R20). The lists read tenant_ids (CrossTenantScope) or every tenant (audited bypass); the other operations
// act in the tenant of X-Tenant-Id (System Admin always writes in one target tenant).
type IntegrityHandlers struct {
	Commands IntegrityCommands
	Queries  IntegrityQueries
}

func integrityOp(id, method, pattern string, tenant httpx.TenantMode, idem httpx.IdempotencyMode, status int) httpx.Operation {
	return httpx.Operation{ID: id, Module: "competition", Method: method, Pattern: pattern, Tenant: tenant, Idempotency: idem,
		SuccessStatus: status, Guard: httpx.GuardPortalStaff | httpx.GuardPlatformRole}
}

const (
	irPath = "/game-admin/integrity-reviews"
	mvPath = "/game-admin/match-voids"
)

// IntegrityOperations are the nine F142 operations (contracts/game-admin.openapi.yaml).
var IntegrityOperations = map[string]httpx.Operation{
	"listIntegrityReviews":   integrityOp("listIntegrityReviews", http.MethodGet, irPath, httpx.TenantNone, httpx.IdempotencyNone, http.StatusOK),
	"createIntegrityReview":  integrityOp("createIntegrityReview", http.MethodPost, irPath, httpx.TenantRequired, httpx.IdempotencyRequired, http.StatusCreated),
	"getIntegrityReview":     integrityOp("getIntegrityReview", http.MethodGet, irPath+"/{review_id}", httpx.TenantRequired, httpx.IdempotencyNone, http.StatusOK),
	"dismissIntegrityReview": integrityOp("dismissIntegrityReview", http.MethodPost, irPath+"/{review_id}:dismiss", httpx.TenantRequired, httpx.IdempotencyRequired, http.StatusOK),
	"listMatchVoids":         integrityOp("listMatchVoids", http.MethodGet, mvPath, httpx.TenantNone, httpx.IdempotencyNone, http.StatusOK),
	"createMatchVoid":        integrityOp("createMatchVoid", http.MethodPost, mvPath, httpx.TenantRequired, httpx.IdempotencyRequired, http.StatusAccepted),
	"getMatchVoid":           integrityOp("getMatchVoid", http.MethodGet, mvPath+"/{void_id}", httpx.TenantRequired, httpx.IdempotencyNone, http.StatusOK),
	"approveMatchVoid":       integrityOp("approveMatchVoid", http.MethodPost, mvPath+"/{void_id}:approve", httpx.TenantRequired, httpx.IdempotencyRequired, http.StatusOK),
	"rejectMatchVoid":        integrityOp("rejectMatchVoid", http.MethodPost, mvPath+"/{void_id}:reject", httpx.TenantRequired, httpx.IdempotencyRequired, http.StatusOK),
}

// RegisterIntegrity mounts the F142 operations.
func RegisterIntegrity(s *httpx.Server, h IntegrityHandlers) error {
	if h.Commands == nil || h.Queries == nil {
		return errors.New("competition: the integrity handlers are required")
	}
	routes := map[string]http.HandlerFunc{"listIntegrityReviews": h.listReviews, "createIntegrityReview": h.createReview,
		"getIntegrityReview": h.getReview, "dismissIntegrityReview": h.dismissReview, "listMatchVoids": h.listVoids,
		"createMatchVoid": h.createVoid, "getMatchVoid": h.getVoid, "approveMatchVoid": h.approveVoid, "rejectMatchVoid": h.rejectVoid}
	for id, fn := range routes {
		if err := s.Handle(IntegrityOperations[id], fn); err != nil {
			return err
		}
	}
	return nil
}

// strictBody decodes a required JSON body without unknown fields (additionalProperties: false).
func strictBody(r *http.Request, v any) error {
	if r.Body == nil {
		return problem.New(problem.BadRequest, "a JSON body is required")
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return problem.New(problem.BadRequest, "invalid JSON body")
	}
	return nil
}

// pathID reads a UUID of the path; a malformed one is 404 (no such resource).
func pathID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := pathUUID(r, name)
	if err != nil {
		fail(w, r, problem.New(problem.NotFound, ""))
		return uuid.Nil, false
	}
	return id, true
}

func (h IntegrityHandlers) listReviews(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out, err := h.Queries.ListReviews(r.Context(), query.ReviewsInput{Status: q.Get("status"), Mode: q.Get("mode"), Cursor: q.Get("cursor"),
		Limit: gaLimit(r)})
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type reviewCreateBody struct {
	MatchID uuid.UUID `json:"match_id"`
	Note    string    `json:"note"`
}

func (h IntegrityHandlers) createReview(w http.ResponseWriter, r *http.Request) {
	var b reviewCreateBody
	if err := strictBody(r, &b); err != nil {
		fail(w, r, err)
		return
	}
	if b.MatchID == uuid.Nil {
		fail(w, r, problem.Invalid("match_id", problem.SubRequired, "match_id is required"))
		return
	}
	out, err := h.Commands.CreateReview(r.Context(), b.MatchID, b.Note)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, out.Body)
}

func (h IntegrityHandlers) getReview(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "review_id")
	if !ok {
		return
	}
	out, err := h.Queries.GetReview(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type noteBody struct {
	Note string `json:"note"`
}

func (h IntegrityHandlers) dismissReview(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "review_id")
	if !ok {
		return
	}
	var b noteBody
	if err := strictBody(r, &b); err != nil {
		fail(w, r, err)
		return
	}
	out, err := h.Commands.DismissReview(r.Context(), id, b.Note)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out.Body)
}

func (h IntegrityHandlers) listVoids(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	in := query.VoidsInput{Status: q.Get("status"), Cursor: q.Get("cursor"), Limit: gaLimit(r)}
	if raw := q.Get("match_id"); raw != "" {
		m, err := uuid.Parse(raw)
		if err != nil {
			fail(w, r, problem.Invalid("/match_id", problem.SubInvalid, "must be a UUID"))
			return
		}
		in.MatchID = &m
	}
	out, err := h.Queries.ListVoids(r.Context(), in)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type voidCreateBody struct {
	MatchID    uuid.UUID  `json:"match_id"`
	ReviewID   *uuid.UUID `json:"review_id"`
	ReasonCode string     `json:"reason_code"`
	ReasonNote string     `json:"reason_note"`
}

func (h IntegrityHandlers) createVoid(w http.ResponseWriter, r *http.Request) {
	var b voidCreateBody
	if err := strictBody(r, &b); err != nil {
		fail(w, r, err)
		return
	}
	if b.MatchID == uuid.Nil {
		fail(w, r, problem.Invalid("match_id", problem.SubRequired, "match_id is required"))
		return
	}
	out, err := h.Commands.CreateVoid(r.Context(), command.VoidInput{MatchID: b.MatchID, ReviewID: b.ReviewID, ReasonCode: b.ReasonCode,
		ReasonNote: b.ReasonNote})
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, out.Body)
}

func (h IntegrityHandlers) getVoid(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "void_id")
	if !ok {
		return
	}
	out, err := h.Queries.GetVoid(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h IntegrityHandlers) approveVoid(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "void_id")
	if !ok {
		return
	}
	out, err := h.Commands.ApproveVoid(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out.Body)
}

func (h IntegrityHandlers) rejectVoid(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "void_id")
	if !ok {
		return
	}
	var b noteBody
	if err := strictBody(r, &b); err != nil {
		fail(w, r, err)
		return
	}
	out, err := h.Commands.RejectVoid(r.Context(), id, b.Note)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out.Body)
}
