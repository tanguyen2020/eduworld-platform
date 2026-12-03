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

// F142 — match void compensation (ADR-0109 §8, specs/142-match-void-review data-model §2, DATABASE_DESIGN §2.8c).

// MatchVoidCompensation — game.match_void_compensations (T): one row per (void, student) once consumer
// game.match_void_compensation has written the compensating entries of that student for one match.voided — the mark of
// idempotency and the source of facade getMatchVoidCompensation. ent needs one id column, so the key (void_id,
// student_id) of the data model is a partial unique index on the live rows (R21) beside the surrogate compensation_id.
type MatchVoidCompensation struct{ ent.Schema }

func (MatchVoidCompensation) Annotations() []schema.Annotation {
	return table("match_void_compensations")
}
func (MatchVoidCompensation) Mixin() []ent.Mixin {
	return []ent.Mixin{entx.Base{PK: entx.PK{Column: "compensation_id"}}}
}
func (MatchVoidCompensation) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("void_id", uuid.UUID{}).Immutable(),
		field.UUID("match_id", uuid.UUID{}).Immutable(),
		field.UUID("student_id", uuid.UUID{}).Immutable(),
		field.Int("xp_entries").Default(0).Immutable(),
		field.Int("season_point_entries").Default(0).Immutable(),
		field.Int("event_point_entries").Default(0).Immutable(),
		field.Time("processed_at").Immutable(),
	}
}
func (MatchVoidCompensation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("void_id", "student_id").Unique().StorageKey("match_void_compensations_void_student_uq").
			Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("tenant_id", "void_id").StorageKey("match_void_compensations_tenant_void_idx"),
	}
}
