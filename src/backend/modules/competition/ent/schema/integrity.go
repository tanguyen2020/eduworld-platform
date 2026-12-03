package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
)

// F142 — match integrity review, void of a match result and recompute of the rating chains (specs/142-match-void-review
// data-model §1, ADR-0109, DATABASE_DESIGN §2.10). Hand-written in the migration: CHECKs, RLS, GRANTs and the varchar(64)[]
// column signal_types of integrity_reviews (ent has no array type).

// IntegrityReview — competition.integrity_reviews (T): one review of a match opened by its integrity signals or by a
// System Admin; at most one open (open, void_requested) per match. Never a consequence by itself (F142-AC-01).
type IntegrityReview struct{ ent.Schema }

func (IntegrityReview) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Schema: "competition", Table: "integrity_reviews"}}
}
func (IntegrityReview) Mixin() []ent.Mixin {
	return []ent.Mixin{entx.Base{PK: entx.PK{Column: "review_id"}}}
}
func (IntegrityReview) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("match_id", uuid.UUID{}).Immutable(),
		field.String("mode").MaxLen(64).Immutable(),
		field.Bool("ranked").Immutable(),
		field.UUID("tournament_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		field.UUID("subject_id", uuid.UUID{}).Immutable(),
		field.UUID("season_id", uuid.UUID{}).Immutable(),
		field.Int16("grade_level").Immutable(),
		field.Time("match_ended_at").Immutable(),
		field.String("source").MaxLen(16).Immutable(),
		field.String("status").MaxLen(32).Default("open"),
		field.Int("signal_count").Default(0),
		field.Float("score_total").Default(0).SchemaType(map[string]string{"postgres": "numeric(7,2)"}),
		field.Time("last_signal_at").Optional().Nillable(),
		field.UUID("void_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("opened_by", uuid.UUID{}).Optional().Nillable().Immutable(),
		field.String("resolution_note").MaxLen(1000).Optional().Nillable(),
		field.UUID("resolved_by", uuid.UUID{}).Optional().Nillable(),
		field.Time("resolved_at").Optional().Nillable(),
	}
}
func (IntegrityReview) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("match_id").Unique().StorageKey("integrity_reviews_match_open_uq").
			Annotations(entsql.IndexWhere("status IN ('open','void_requested') AND deleted_at IS NULL")),
		index.Fields("tenant_id", "status", "created_at").StorageKey("integrity_reviews_queue_idx"),
		index.Fields("tenant_id", "match_id").StorageKey("integrity_reviews_match_idx"),
	}
}

// MatchVoid — competition.match_voids (T): a proposed void of a match result decided by a second System Admin
// (four-eyes: decided_by <> requested_by, use case and CHECK); at most one pending or approved void per match.
type MatchVoid struct{ ent.Schema }

func (MatchVoid) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Schema: "competition", Table: "match_voids"}}
}
func (MatchVoid) Mixin() []ent.Mixin {
	return []ent.Mixin{entx.Base{PK: entx.PK{Column: "void_id"}}}
}
func (MatchVoid) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("match_id", uuid.UUID{}).Immutable(),
		field.UUID("review_id", uuid.UUID{}).Optional().Nillable(),
		field.String("mode").MaxLen(64).Immutable(),
		field.Bool("ranked").Immutable(),
		field.Bool("rated").Immutable(),
		field.UUID("season_id", uuid.UUID{}).Immutable(),
		field.UUID("subject_id", uuid.UUID{}).Immutable(),
		field.Int16("grade_level").Immutable(),
		field.UUID("tournament_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		field.UUID("tournament_node_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		field.Time("match_ended_at").Immutable(),
		field.UUID("completed_event_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		field.String("reason_code").MaxLen(64).Immutable(),
		field.String("reason_note").MaxLen(1000).Immutable(),
		field.String("status").MaxLen(32).Default("pending_approval"),
		field.UUID("requested_by", uuid.UUID{}).Immutable(),
		field.Time("requested_at").Immutable(),
		field.UUID("decided_by", uuid.UUID{}).Optional().Nillable(),
		field.Time("decided_at").Optional().Nillable(),
		field.String("decision_note").MaxLen(1000).Optional().Nillable(),
		field.Int("points_entries").Default(0),
		field.Bool("bracket_annotated").Default(false),
	}
}
func (MatchVoid) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("match_id").Unique().StorageKey("match_voids_match_live_uq").
			Annotations(entsql.IndexWhere("status IN ('pending_approval','approved') AND deleted_at IS NULL")),
		index.Fields("tenant_id", "status", "requested_at").StorageKey("match_voids_queue_idx"),
	}
}

// RatingRecompute — competition.rating_recomputes (T): the recompute of one rating key of one student after an approved
// void (pending → done | not_applicable | failed), unique (void, student, key) so a redelivered match.voided or the retry
// job never recomputes twice.
type RatingRecompute struct{ ent.Schema }

func (RatingRecompute) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Schema: "competition", Table: "rating_recomputes"}}
}
func (RatingRecompute) Mixin() []ent.Mixin {
	return []ent.Mixin{entx.Base{PK: entx.PK{Column: "recompute_id"}}}
}
func (RatingRecompute) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("school_id", uuid.UUID{}).Immutable(),
		field.UUID("void_id", uuid.UUID{}).Immutable(),
		field.UUID("student_id", uuid.UUID{}).Immutable(),
		field.UUID("subject_id", uuid.UUID{}).Immutable(),
		field.UUID("season_id", uuid.UUID{}).Immutable(),
		field.String("mode").MaxLen(64).Immutable(),
		field.String("status").MaxLen(32).Default("pending"),
		field.UUID("from_match_id", uuid.UUID{}).Optional().Nillable(),
		field.Int("matches_replayed").Default(0),
		field.JSON("before", map[string]any{}).Optional(),
		field.JSON("after", map[string]any{}).Optional(),
		field.Int16("attempts").Default(0),
		field.Time("next_attempt_at").Optional().Nillable(),
		field.String("last_error").MaxLen(255).Optional().Nillable(),
		field.Time("completed_at").Optional().Nillable(),
	}
}
func (RatingRecompute) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("void_id", "student_id", "mode", "subject_id", "season_id").Unique().StorageKey("rating_recomputes_key_uq").
			Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("status", "next_attempt_at").StorageKey("rating_recomputes_retry_idx"),
		index.Fields("tenant_id", "void_id").StorageKey("rating_recomputes_void_idx"),
	}
}

// RatingRecomputeStep — competition.rating_recompute_steps (TA): one replayed match of a recompute (the RD steps before
// it, the opponent recorded at the match, the outcome and the state before/after). Insert only.
type RatingRecomputeStep struct{ ent.Schema }

func (RatingRecomputeStep) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Schema: "competition", Table: "rating_recompute_steps"}}
}
func (RatingRecomputeStep) Mixin() []ent.Mixin {
	return []ent.Mixin{entx.TenantAppendOnly{PK: entx.PK{Column: "step_id"}}}
}
func (RatingRecomputeStep) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("recompute_id", uuid.UUID{}).Immutable(),
		field.Int("seq").Immutable(),
		field.UUID("student_id", uuid.UUID{}).Immutable(),
		field.UUID("match_id", uuid.UUID{}).Immutable(),
		field.Int16("rd_idle_steps").Immutable(),
		field.JSON("opponent", map[string]any{}).Immutable(),
		field.Float("outcome").Immutable().SchemaType(map[string]string{"postgres": "numeric(2,1)"}),
		field.UUID("rule_version_id", uuid.UUID{}).Immutable(),
		field.JSON("before", map[string]any{}).Immutable(),
		field.JSON("after", map[string]any{}).Immutable(),
	}
}
func (RatingRecomputeStep) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("recompute_id", "seq").Unique().StorageKey("rating_recompute_steps_seq_uq"),
	}
}

// BracketNodeAnnotation — competition.bracket_node_annotations (TA): the note "match voided" of a bracket node, shown to
// the organizer and the System Admin only; bracket_nodes is never changed (F142-AC-24).
type BracketNodeAnnotation struct{ ent.Schema }

func (BracketNodeAnnotation) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Schema: "competition", Table: "bracket_node_annotations"}}
}
func (BracketNodeAnnotation) Mixin() []ent.Mixin {
	return []ent.Mixin{entx.TenantAppendOnly{PK: entx.PK{Column: "annotation_id"}}}
}
func (BracketNodeAnnotation) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("tournament_id", uuid.UUID{}).Immutable(),
		field.UUID("node_id", uuid.UUID{}).Immutable(),
		field.String("kind").MaxLen(32).Immutable(),
		field.UUID("void_id", uuid.UUID{}).Immutable(),
		field.String("reason_code").MaxLen(64).Immutable(),
	}
}
func (BracketNodeAnnotation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("node_id", "void_id").Unique().StorageKey("bracket_node_annotations_node_void_uq"),
		index.Fields("tenant_id", "tournament_id").StorageKey("bracket_node_annotations_tournament_idx"),
	}
}
