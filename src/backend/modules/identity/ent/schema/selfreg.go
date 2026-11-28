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

// SelfRegistration — identity.self_registrations (T): the registration and parent-consent evidence of a student who
// self-registered in the game (F135, ADR-0104). tenant_id is always the common tenant. Server time, terms version,
// HMAC of the device id (versioned key), platform and client version; never a raw IP or user agent (R23). The parent
// email is optional: AES-GCM encrypted column + HMAC (send limit per address); cleared by anonymization.
type SelfRegistration struct{ ent.Schema }

func (SelfRegistration) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Schema: "identity", Table: "self_registrations"}}
}
func (SelfRegistration) Mixin() []ent.Mixin {
	return []ent.Mixin{entx.Base{PK: entx.PK{Column: "self_registration_id"}}}
}
func (SelfRegistration) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		field.String("terms_version").MaxLen(32).Immutable(),
		field.String("terms_locale").MaxLen(8).Immutable(),
		field.Time("consented_at").Immutable(),
		field.String("device_id_hash").MaxLen(64).Immutable(),
		field.Int16("device_hash_key_version").Immutable(),
		field.String("platform").MaxLen(16).Immutable(),
		field.String("client_version").MaxLen(32).Immutable(),
		field.Bytes("parent_email_enc").Optional().Nillable().Sensitive(),
		field.String("parent_email_hash").MaxLen(64).Optional().Nillable(),
		field.Time("parent_email_confirmed_at").Optional().Nillable(),
	}
}
func (SelfRegistration) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id").Unique().StorageKey("self_registrations_user_uq").
			Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("device_id_hash", "created_at").StorageKey("self_registrations_device_idx"),
		index.Fields("created_at").StorageKey("self_registrations_created_idx"),
		index.Fields("parent_email_hash").StorageKey("self_registrations_email_idx").
			Annotations(entsql.IndexWhere("parent_email_hash IS NOT NULL AND deleted_at IS NULL")),
	}
}

// RecoveryCode — identity.recovery_codes (T): the argon2id hash (PHC string) of the recovery code of a self-registered
// student; one active code per account (partial unique), revoked when used, rotated, reset by a System Admin or
// anonymized.
type RecoveryCode struct{ ent.Schema }

func (RecoveryCode) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Schema: "identity", Table: "recovery_codes"}}
}
func (RecoveryCode) Mixin() []ent.Mixin {
	return []ent.Mixin{entx.Base{PK: entx.PK{Column: "recovery_code_id"}}}
}
func (RecoveryCode) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		field.String("code_hash").MaxLen(128).Immutable().Sensitive(),
		field.Time("used_at").Optional().Nillable(),
		field.Time("revoked_at").Optional().Nillable(),
		field.String("revoke_reason").MaxLen(32).Optional().Nillable(),
	}
}
func (RecoveryCode) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id").Unique().StorageKey("recovery_codes_active_uq").
			Annotations(entsql.IndexWhere("used_at IS NULL AND revoked_at IS NULL AND deleted_at IS NULL")),
	}
}

// RecoveryAttempt — identity.recovery_attempts (TA): one try of the password recovery (by code or parent link request),
// keyed by HMACs of the normalized username and of the device id; counted from PostgreSQL for recovery_attempt_limit
// (R9). Append-only; anonymized (hashes cleared) after recovery_attempt_retention.
type RecoveryAttempt struct{ ent.Schema }

func (RecoveryAttempt) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Schema: "identity", Table: "recovery_attempts"}}
}
func (RecoveryAttempt) Mixin() []ent.Mixin {
	return []ent.Mixin{entx.TenantAppendOnly{PK: entx.PK{Column: "recovery_attempt_id"}}}
}
func (RecoveryAttempt) Fields() []ent.Field {
	return []ent.Field{
		field.String("username_norm_hash").MaxLen(64).Optional().Nillable(),
		field.String("device_id_hash").MaxLen(64).Optional().Nillable(),
		field.Time("attempted_at").Immutable(),
		field.String("kind").MaxLen(16).Immutable(),
		field.String("result").MaxLen(16).Immutable(),
	}
}
func (RecoveryAttempt) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("username_norm_hash", "attempted_at").StorageKey("recovery_attempts_username_idx"),
		index.Fields("device_id_hash", "attempted_at").StorageKey("recovery_attempts_device_idx"),
	}
}

// ParentLinkToken — identity.parent_link_tokens (T): one-time link of the parent email (email confirmation or password
// reset); only the SHA-256 of the token is stored. A new token of the same kind supersedes (soft-deletes) the unused one.
type ParentLinkToken struct{ ent.Schema }

func (ParentLinkToken) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Schema: "identity", Table: "parent_link_tokens"}}
}
func (ParentLinkToken) Mixin() []ent.Mixin {
	return []ent.Mixin{entx.Base{PK: entx.PK{Column: "parent_link_token_id"}}}
}
func (ParentLinkToken) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		field.String("kind").MaxLen(24).Immutable(),
		field.String("token_hash").MaxLen(64).Immutable(),
		field.Time("expires_at").Immutable(),
		field.Time("used_at").Optional().Nillable(),
	}
}
func (ParentLinkToken) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("token_hash").Unique().StorageKey("parent_link_tokens_hash_uq"),
		index.Fields("user_id", "kind").Unique().StorageKey("parent_link_tokens_active_uq").
			Annotations(entsql.IndexWhere("used_at IS NULL AND deleted_at IS NULL")),
	}
}
