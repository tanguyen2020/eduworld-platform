package consumer

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/domain/notification"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/infrastructure/messaging"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// NotificationCreator is the CreateNotifications use case (command.Notifications).
type NotificationCreator interface {
	FromEvent(ctx context.Context, src notification.Source, recipients []uuid.UUID, actor *uuid.UUID) (int, error)
	FromAssignment(ctx context.Context, src notification.Source, assignment uuid.UUID) (int, error)
	FromClubManagers(ctx context.Context, src notification.Source, club uuid.UUID, actor uuid.UUID) (int, error)
}

// Notifier is the handler of the consumers chat.notify_* (F123 T001, T017): it decodes the source event (payload schema
// of its producer), checks the tenant of the payload against the envelope and hands the recipients to
// CreateNotifications. Idempotency is processed_events (same transaction) plus the unique key of social.notifications;
// a payload error goes to the DLQ at once; any other error (module learning down) is retried, then dead-lettered
// (F123-AC-07). Payloads carry ids only: nothing is logged (R14).
type Notifier struct{ H NotificationCreator }

// NotifierConfig overrides the delivery policy of the consumers (tests); zero values keep the pkg/outbox defaults.
type NotifierConfig struct {
	MaxDeliver int
	BackOff    []time.Duration
}

// NotifierNames are the durable consumers of the notifier, one per producer stream (+ the moderation notices of chat).
var NotifierNames = []string{messaging.NotifyFriendRequestName, messaging.NotifyModerationName, messaging.NotifyPartyInvitationName,
	messaging.NotifyAssignmentName, messaging.NotifyProgressionName, messaging.NotifyClubName, messaging.NotifyMatchVoidName}

// NotifierOptions returns the options of the consumer name (one of NotifierNames).
func NotifierOptions(name string, h Notifier, cfg NotifierConfig, uow *entx.UnitOfWork, dlq *sql.DB, js jetstream.JetStream) outbox.ConsumerOptions {
	r := messaging.Notifiers[name]
	return outbox.ConsumerOptions{Module: "chat", Name: name, Stream: r.Stream, Subjects: messaging.Subjects(r.Producer, r.Events),
		MaxSchema: r.MaxSchema, MaxDeliver: cfg.MaxDeliver, BackOff: cfg.BackOff, UoW: uow, DLQDB: dlq, JS: js, Handler: h.Handle}
}

// Handle implements outbox.Handler.
func (c Notifier) Handle(ctx context.Context, e outbox.Envelope) error {
	if _, ok := notification.MessageCatalog[e.EventType]; !ok {
		return nil
	}
	tenant, err := envTenant(e)
	if err != nil {
		return outbox.Permanent(err)
	}
	src := notification.Source{EventID: e.EventID, EventType: e.EventType, TenantID: tenant, OccurredAt: e.OccurredAt}
	switch e.EventType {
	case notification.EventFriendRequestSent:
		var p struct {
			RequestID   uuid.UUID `json:"request_id"`
			TenantID    uuid.UUID `json:"tenant_id"`
			RequesterID uuid.UUID `json:"requester_id"`
			AddresseeID uuid.UUID `json:"addressee_id"`
		}
		if err := decode(e, &p); err != nil {
			return outbox.Permanent(err)
		}
		if p.TenantID != tenant || p.RequestID == uuid.Nil || p.RequesterID == uuid.Nil || p.AddresseeID == uuid.Nil {
			return outbox.Permanent(invalid(e.EventType, "tenant_id/request_id/requester_id/addressee_id"))
		}
		src.RefID = &p.RequestID
		return c.one(ctx, src, p.AddresseeID, &p.RequesterID)
	case notification.EventPartyInvitation:
		var p struct {
			InvitationID uuid.UUID `json:"invitation_id"`
			TenantID     uuid.UUID `json:"tenant_id"`
			InviterID    uuid.UUID `json:"inviter_id"`
			InviteeID    uuid.UUID `json:"invitee_id"`
		}
		if err := decode(e, &p); err != nil {
			return outbox.Permanent(err)
		}
		if p.TenantID != tenant || p.InvitationID == uuid.Nil || p.InviterID == uuid.Nil || p.InviteeID == uuid.Nil {
			return outbox.Permanent(invalid(e.EventType, "tenant_id/invitation_id/inviter_id/invitee_id"))
		}
		src.RefID = &p.InvitationID
		return c.one(ctx, src, p.InviteeID, &p.InviterID)
	case notification.EventAssignmentPublish, notification.EventAssignmentResults:
		var p struct {
			AssignmentID uuid.UUID `json:"assignment_id"`
			Status       *string   `json:"status"`
		}
		if err := decode(e, &p); err != nil {
			return outbox.Permanent(err)
		}
		if p.AssignmentID == uuid.Nil {
			return outbox.Permanent(invalid(e.EventType, "assignment_id"))
		}
		// assignment.published carries the status: only an open assignment is new work (F123-AC-02).
		if e.EventType == notification.EventAssignmentPublish && (p.Status == nil || *p.Status != "open") {
			return nil
		}
		src.RefID = &p.AssignmentID
		_, err := c.H.FromAssignment(ctx, src, p.AssignmentID)
		return notifyResult(err)
	case notification.EventLevelReached, notification.EventAchievementUnlock:
		return c.progression(ctx, e, src)
	case notification.EventClubInvitation, notification.EventClubJoinRequested, notification.EventClubApproved:
		return c.club(ctx, e, src, tenant)
	case notification.EventMatchVoided:
		return c.matchVoided(ctx, e, src, tenant)
	case notification.EventReportResolved:
		var p struct {
			TenantID   uuid.UUID `json:"tenant_id"`
			ReportID   uuid.UUID `json:"report_id"`
			ReporterID uuid.UUID `json:"reporter_id"`
		}
		if err := decode(e, &p); err != nil {
			return outbox.Permanent(err)
		}
		if p.TenantID != tenant || p.ReportID == uuid.Nil || p.ReporterID == uuid.Nil {
			return outbox.Permanent(invalid(e.EventType, "tenant_id/report_id/reporter_id"))
		}
		src.RefID = &p.ReportID
		return c.one(ctx, src, p.ReporterID, nil)
	}
	return nil
}

// matchVoided handles match.voided (owner F142, payload schema of module competition): every participant of the envelope
// tenant gets match_result_adjusted (the RecipientPolicy keeps the active students of that tenant only — a removed or
// deactivated student and a participant of another tenant are skipped; the other tenant gets its own envelope). The
// notification is keyed by the void, not by the envelope: source_event_id = void_id and created_at = voided_at, so a
// redelivery and a second envelope of the same void map to the same unique row (F142-AC-26). No param, no actor (R16).
func (c Notifier) matchVoided(ctx context.Context, e outbox.Envelope, src notification.Source, tenant uuid.UUID) error {
	var p struct {
		VoidID       uuid.UUID `json:"void_id"`
		MatchID      uuid.UUID `json:"match_id"`
		VoidedAt     time.Time `json:"voided_at"`
		Participants []struct {
			StudentID uuid.UUID `json:"student_id"`
			TenantID  uuid.UUID `json:"tenant_id"`
		} `json:"participants"`
	}
	if err := decode(e, &p); err != nil {
		return outbox.Permanent(err)
	}
	if p.VoidID == uuid.Nil || p.MatchID == uuid.Nil || p.VoidedAt.IsZero() || len(p.Participants) == 0 {
		return outbox.Permanent(invalid(e.EventType, "void_id/match_id/voided_at/participants"))
	}
	recipients := make([]uuid.UUID, 0, len(p.Participants))
	for _, pt := range p.Participants {
		if pt.TenantID == tenant && pt.StudentID != uuid.Nil {
			recipients = append(recipients, pt.StudentID)
		}
	}
	if len(recipients) == 0 {
		return nil
	}
	src.EventID, src.OccurredAt, src.RefID = p.VoidID, p.VoidedAt, &p.MatchID
	_, err := c.H.FromEvent(ctx, src, recipients, nil)
	return notifyResult(err)
}

// club handles the club events of module chat (delta F120/F123): club.invitation_sent → the invitee (nickname of the
// inviter); club.join_requested → the active owner and officers (nickname of the requester); club.approved → the owner
// when school staff approved a pending club (approver_id set and not the owner; a club created active notifies nobody).
// The deep link is open_club {id: club_id}; the payload carries ids only (R16).
func (c Notifier) club(ctx context.Context, e outbox.Envelope, src notification.Source, tenant uuid.UUID) error {
	var p struct {
		ClubID      uuid.UUID  `json:"club_id"`
		TenantID    uuid.UUID  `json:"tenant_id"`
		InviterID   uuid.UUID  `json:"inviter_id"`
		InviteeID   uuid.UUID  `json:"invitee_id"`
		RequesterID uuid.UUID  `json:"requester_id"`
		OwnerID     uuid.UUID  `json:"owner_id"`
		ApproverID  *uuid.UUID `json:"approver_id"`
	}
	if err := decode(e, &p); err != nil {
		return outbox.Permanent(err)
	}
	if p.TenantID != tenant || p.ClubID == uuid.Nil {
		return outbox.Permanent(invalid(e.EventType, "tenant_id/club_id"))
	}
	src.RefID = &p.ClubID
	switch e.EventType {
	case notification.EventClubInvitation:
		if p.InviterID == uuid.Nil || p.InviteeID == uuid.Nil {
			return outbox.Permanent(invalid(e.EventType, "inviter_id/invitee_id"))
		}
		return c.one(ctx, src, p.InviteeID, &p.InviterID)
	case notification.EventClubJoinRequested:
		if p.RequesterID == uuid.Nil {
			return outbox.Permanent(invalid(e.EventType, "requester_id"))
		}
		_, err := c.H.FromClubManagers(ctx, src, p.ClubID, p.RequesterID)
		return notifyResult(err)
	}
	if p.OwnerID == uuid.Nil {
		return outbox.Permanent(invalid(e.EventType, "owner_id"))
	}
	if p.ApproverID == nil || *p.ApproverID == p.OwnerID {
		return nil // created active (auto) or approved by the owner: nothing new to tell
	}
	return c.one(ctx, src, p.OwnerID, nil)
}

func (c Notifier) one(ctx context.Context, src notification.Source, recipient uuid.UUID, actor *uuid.UUID) error {
	_, err := c.H.FromEvent(ctx, src, []uuid.UUID{recipient}, actor)
	return notifyResult(err)
}

// progression handles level.reached and achievement.unlocked (owner F074/F075, payload schemas of module game): the
// student is student_id of the payload, else the envelope subject of type student; params level (to_level) / tier.
func (c Notifier) progression(ctx context.Context, e outbox.Envelope, src notification.Source) error {
	var p struct {
		StudentID     uuid.UUID       `json:"student_id"`
		ToLevel       *int            `json:"to_level"`
		AchievementID uuid.UUID       `json:"achievement_id"`
		Tier          json.RawMessage `json:"tier"`
	}
	if err := decode(e, &p); err != nil {
		return outbox.Permanent(err)
	}
	student := p.StudentID
	if student == uuid.Nil && e.Subject.Type == "student" {
		if id, err := uuid.Parse(e.Subject.ID); err == nil {
			student = id
		}
	}
	if student == uuid.Nil {
		return outbox.Permanent(invalid(e.EventType, "student_id"))
	}
	src.Params = map[string]string{}
	if e.EventType == notification.EventLevelReached {
		if p.ToLevel == nil || *p.ToLevel < 1 {
			return outbox.Permanent(invalid(e.EventType, "to_level"))
		}
		src.Params["level"] = strconv.Itoa(*p.ToLevel)
	} else {
		if p.AchievementID == uuid.Nil {
			return outbox.Permanent(invalid(e.EventType, "achievement_id"))
		}
		src.RefID = &p.AchievementID
		if tier := tierOf(p.Tier); tier != "" {
			src.Params["tier"] = tier
		}
	}
	return c.one(ctx, src, student, nil)
}

// tierOf reads the tier of achievement.unlocked as a short string or a number.
func tierOf(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil && len(s) <= 64 {
		return s
	}
	var n json.Number
	if json.Unmarshal(raw, &n) == nil {
		return n.String()
	}
	return ""
}

// notifyResult keeps a domain refusal of the payload permanent (DLQ at once); anything else is retried.
func notifyResult(err error) error {
	if errors.Is(err, notification.ErrParam) || errors.Is(err, notification.ErrUnknownSource) {
		return outbox.Permanent(err)
	}
	return err
}
