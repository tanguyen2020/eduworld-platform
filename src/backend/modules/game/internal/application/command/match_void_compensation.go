package command

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
)

// MatchVoided is match.voided of module competition as module game uses it (F142): the void, the match, the event id of
// match.completed (nil when no result was recorded) and the participants of the envelope tenant.
type MatchVoided struct {
	EventID          uuid.UUID // event id of match.voided: source_event_id of the point compensations
	VoidID           uuid.UUID
	MatchID          uuid.UUID
	CompletedEventID *uuid.UUID
	Students         []uuid.UUID
}

// MatchVoidCompensation is the use case behind consumer game.match_void_compensation (F142-AC-21, ADR-0109 §8): for each
// participant of the envelope tenant it writes one compensating entry per original entry the match credited — XP whose
// source is the match (reason adjustment, source_type match_void, source_id = void_id, xp.awarded negative), season track
// and event points credited from match.completed (source_code match.voided, negative delta) — never below a balance of 0,
// never lowering the level, the season-track tier or a reached milestone, never revoking a granted reward; then one
// match_void_compensations row. Runs in the consumer transaction (TenantScope of the envelope); idempotent per (void,
// student) through that row and per (void, original entry) through the ledger keys.
type MatchVoidCompensation struct {
	XP      write.ProgressionStore
	LiveOps write.LiveOpsStore
	Store   write.MatchVoidStore
	Events  write.EventPublisher
	Now     func() time.Time
}

func (h MatchVoidCompensation) now() time.Time {
	if h.Now != nil {
		return h.Now().UTC()
	}
	return time.Now().UTC()
}

// Compensate runs the compensation of every student of in (all of tenant).
func (h MatchVoidCompensation) Compensate(ctx context.Context, tenant uuid.UUID, in MatchVoided) (err error) {
	ctx, done := observability.UseCase(ctx, "game.command.CompensateMatchVoid")
	defer func() { done(err) }()
	if h.XP == nil || h.LiveOps == nil || h.Store == nil || h.Events == nil {
		return errors.New("match void compensation: not wired")
	}
	for _, s := range in.Students {
		if err := h.student(ctx, tenant, s, in); err != nil {
			return err
		}
	}
	return nil
}

func (h MatchVoidCompensation) student(ctx context.Context, tenant, student uuid.UUID, in MatchVoided) error {
	if err := h.XP.LockStudent(ctx, student); err != nil {
		return err
	}
	if err := h.LiveOps.LockStudent(ctx, student); err != nil {
		return err
	}
	done, err := h.Store.Compensated(ctx, tenant, in.VoidID, student)
	if err != nil || done {
		return err
	}
	now := h.now()
	row := write.MatchVoidCompensationRow{ID: ids.New(), TenantID: tenant, VoidID: in.VoidID, MatchID: in.MatchID, StudentID: student, At: now}
	if row.XPEntries, err = h.xp(ctx, tenant, student, in, now); err != nil {
		return err
	}
	if in.CompletedEventID != nil {
		if row.SeasonPointEntries, err = h.seasonPoints(ctx, tenant, student, *in.CompletedEventID, in.EventID, now); err != nil {
			return err
		}
		if row.EventPointEntries, err = h.eventPoints(ctx, tenant, student, *in.CompletedEventID, in.EventID, now); err != nil {
			return err
		}
	}
	_, err = h.Store.InsertCompensation(ctx, row)
	return err
}

// xp compensates the XP entries whose source is the match: the cache drops by the amount (at most to 0), the level stays.
func (h MatchVoidCompensation) xp(ctx context.Context, tenant, student uuid.UUID, in MatchVoided, now time.Time) (int, error) {
	entries, err := h.Store.MatchXPEntries(ctx, tenant, student, in.MatchID)
	if err != nil || len(entries) == 0 {
		return 0, err
	}
	state, err := h.XP.Progress(ctx, tenant, student)
	if err != nil || state == nil {
		return 0, err
	}
	n := 0
	var events []write.Event
	for _, orig := range entries {
		take := min(int64(orig.Amount), state.XPTotal)
		if take <= 0 {
			continue // nothing left to take back: no zero posting
		}
		school := state.SchoolID
		e := write.XpEntry{ID: ids.New(), TenantID: tenant, StudentID: student, SchoolID: &school, Amount: int(-take),
			ReasonCode: write.ReasonAdjustment, SourceType: write.XPSourceMatchVoid, SourceCode: write.PointSourceMatchVoided, SourceID: in.VoidID,
			IdempotencyKey: Key("match_void", in.VoidID.String(), orig.ID.String()), At: now}
		ok, err := h.XP.InsertEntry(ctx, e)
		if err != nil {
			return 0, err
		}
		if !ok {
			continue // replay of this (void, original entry)
		}
		state.XPTotal -= take
		n++
		events = append(events, write.Event{Type: EventXPAwarded, SubjectType: "student", SubjectID: student.String(), PartitionKey: student.String(),
			TenantID: &tenant, OccurredAt: now, Payload: xpAwardedPayload(e, state.XPTotal, state.Level)})
	}
	if n == 0 {
		return 0, nil
	}
	if err := h.XP.SaveProgress(ctx, tenant, student, *state); err != nil {
		return 0, err
	}
	for _, ev := range events {
		if err := h.Events.Publish(ctx, ev); err != nil {
			return 0, err
		}
	}
	return n, nil
}

// seasonPoints compensates the season points credited from match.completed: the points drop (at most to 0), the tier and
// the claimed tiers stay.
func (h MatchVoidCompensation) seasonPoints(ctx context.Context, tenant, student, completed, voided uuid.UUID, now time.Time) (int, error) {
	entries, err := h.Store.MatchSeasonPoints(ctx, tenant, student, completed)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, orig := range entries {
		p, err := h.LiveOps.LockSeasonProgress(ctx, tenant, orig.Ref, student)
		if err != nil {
			return 0, err
		}
		if p == nil {
			continue
		}
		take := min(orig.Delta, p.Points)
		if take <= 0 {
			continue
		}
		ok, err := h.LiveOps.InsertSeasonPoints(ctx, write.PointEntry{ID: ids.New(), TenantID: tenant, Ref: orig.Ref, StudentID: student, Delta: -take,
			SourceCode: write.PointSourceMatchVoided, SourceEventID: voided, Day: orig.Day, At: now})
		if err != nil {
			return 0, err
		}
		if !ok {
			continue
		}
		p.Points -= take
		if err := h.LiveOps.SaveSeasonProgress(ctx, *p, now); err != nil {
			return 0, err
		}
		n++
	}
	return n, nil
}

// eventPoints compensates the event points credited from match.completed: the points drop (at most to 0), the reached,
// claimed and auto-granted milestones stay.
func (h MatchVoidCompensation) eventPoints(ctx context.Context, tenant, student, completed, voided uuid.UUID, now time.Time) (int, error) {
	entries, err := h.Store.MatchEventPoints(ctx, tenant, student, completed)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, orig := range entries {
		p, err := h.LiveOps.LockParticipation(ctx, tenant, orig.Ref, student)
		if err != nil {
			return 0, err
		}
		if p == nil {
			continue
		}
		take := min(orig.Delta, p.Points)
		if take <= 0 {
			continue
		}
		ok, err := h.LiveOps.InsertEventPoints(ctx, write.PointEntry{ID: ids.New(), TenantID: tenant, Ref: orig.Ref, StudentID: student, Delta: -take,
			SourceCode: write.PointSourceMatchVoided, SourceEventID: voided, Day: orig.Day, At: now})
		if err != nil {
			return 0, err
		}
		if !ok {
			continue
		}
		p.Points -= take
		if err := h.LiveOps.SaveParticipation(ctx, *p, now); err != nil {
			return 0, err
		}
		n++
	}
	return n, nil
}
