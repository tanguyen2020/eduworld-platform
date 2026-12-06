// Package read holds the read-context ports of module identity (ADR-0087): read models only read, in a
// READ ONLY session (replica allowed), never write, never publish events.
package read

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/settings"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/page"
)

// TenantFilter selects tenants for listTenants.
type TenantFilter struct {
	Q          string // code or name contains (case-insensitive)
	TenantType string
	After      *page.Cursor
	Limit      int
}

// TenantReadModel lists tenants (platform.tenants, G) ordered by code then id.
type TenantReadModel interface {
	// ListTenants returns up to f.Limit+1 rows so the caller knows whether more exist.
	ListTenants(ctx context.Context, f TenantFilter) ([]dto.Tenant, error)
}

// TenantOrg is a tenant the user belongs to and its Keycloak Organization (nil until created).
type TenantOrg struct {
	TenantID uuid.UUID
	OrgID    *uuid.UUID
}

// UserMembership is what Keycloak membership must mirror for one user (F010 US4).
type UserMembership struct {
	KeycloakUserID string // subject of the local-realm identity; "" when the user has no Keycloak account
	Tenants        []TenantOrg
	// TenantStaff: the user is staff with at least one valid UserRole of a tenant (realm role tenant_staff).
	TenantStaff bool
	// PlatformStaff: the user is staff with at least one valid platform UserRole (realm role platform_staff).
	PlatformStaff bool
}

// MembershipReader reads a user's memberships across tenants (platform read, bypass platform_job).
type MembershipReader interface {
	MembershipOf(ctx context.Context, userID uuid.UUID) (UserMembership, error)
}

// OrgMembershipReader lists, per tenant, the Organization and the Keycloak subjects that should be members
// (platform read for the reconciliation job, F010-AC-22).
type OrgMembershipReader interface {
	TenantOrgs(ctx context.Context) ([]TenantOrg, error)
	ExpectedMembers(ctx context.Context, tenantID uuid.UUID) (map[string]bool, error)
}

// SchoolFilter selects schools of the scope (the scope decides the visible tenants).
type SchoolFilter struct {
	TenantID     *uuid.UUID  // restrict to one tenant (System Admin path); nil = every tenant of the scope
	SchoolIDs    []uuid.UUID // restrict to these schools (school-limited grants); nil = no restriction
	Status       string
	ProvinceCode string
	Level        string
	Q            string
	After        *page.Cursor
	Limit        int
}

// OrgReadModel reads the catalog and the organization of the scope (keyset pages return Limit+1 rows).
type OrgReadModel interface {
	// Countries is one keyset page of the live countries ordered by country_code, after the code after (nil = first
	// page); limit rows (the query layer asks limit+1).
	Countries(ctx context.Context, after *string, limit int) ([]dto.Country, error)
	// Provinces is one keyset page (code, province_id) of the provinces of a country (optionally by status).
	Provinces(ctx context.Context, country, status string, after *page.Cursor, limit int) ([]dto.Province, error)
	Schools(ctx context.Context, f SchoolFilter) ([]dto.School, error)
	School(ctx context.Context, id uuid.UUID) (dto.School, error)
	// AcademicYears returns the live academic years of a school of the scope, newest first (listSchoolAcademicYears).
	AcademicYears(ctx context.Context, schoolID uuid.UUID) ([]dto.SchoolAcademicYear, error)
	StudentSummary(ctx context.Context, studentID uuid.UUID) (dto.StudentSummary, error)
	// GradeStudents returns the effective students of one grade of a school (ADR-0095), ordered by
	// (display_name, student_id); a school outside the scope is problem NotFound.
	GradeStudents(ctx context.Context, f GradeStudentFilter) ([]dto.GradeStudent, error)
}

// GradeStudentFilter selects the students of one grade of one school (listTenantGradeStudents).
type GradeStudentFilter struct {
	SchoolID uuid.UUID
	Grade    int
	Q        string // display name, username or student code (case-insensitive substring)
	// AccountSource filters by account source (sis, manual, platform_common, self_registration; "" = all — F135-AC-31).
	AccountSource string
	After         *page.Cursor
	Limit         int
}

// SnapshotEntityTypes are the entities of listProjectionSnapshot.
var SnapshotEntityTypes = map[string]bool{"tenant": true, "school": true, "student": true}

// SnapshotItem is one ProjectionSnapshotItem: the fields of the projection event payload (no PII beyond
// them), the aggregate version and whether the source row is soft-deleted.
type SnapshotItem struct {
	EntityType    string
	EntityID      uuid.UUID
	TenantID      uuid.UUID
	SourceVersion int64
	Deleted       bool
	DeletedAt     *time.Time // soft-delete time of the source row (nil when live)
	Data          map[string]any
}

// SnapshotReader pages the current state of one entity type ordered by id, soft-deleted rows included.
type SnapshotReader interface {
	Snapshot(ctx context.Context, entityType string, tenantID *uuid.UUID, afterID *uuid.UUID, limit int) ([]SnapshotItem, error)
}

// SisIssueFilter filters reconciliation issues of the scope, newest first (issue_id < After).
type SisIssueFilter struct {
	SchoolIDs    []uuid.UUID // nil = every school of the scope
	SchoolID     *uuid.UUID
	ConnectionID *uuid.UUID
	ImportID     *uuid.UUID // issues raised by the run of one CSV import of SchoolID (import outside it → NotFound)
	Type, Status string
	After        *page.Cursor
	Limit        int
}

// SisIssueReadModel reads sis.reconciliation_issues.
type SisIssueReadModel interface {
	Issues(ctx context.Context, f SisIssueFilter) ([]dto.SisIssue, error)
	// SchoolVisible reports whether a live school exists in the scope (school-scoped routes answer 404 otherwise).
	SchoolVisible(ctx context.Context, schoolID uuid.UUID) (bool, error)
}

// SisImportReadModel reads sis.sis_imports and the record errors of their run.
type SisImportReadModel interface {
	// Import returns an import of the scope (problem NotFound otherwise).
	Import(ctx context.Context, id uuid.UUID) (dto.SisImport, error)
	// RunErrors returns up to limit record errors of a run, by row.
	RunErrors(ctx context.Context, runID uuid.UUID, limit int) ([]dto.SisRecordError, error)
}

// SchoolImportReadModel reads platform.school_imports (platform scope; F011 T039).
type SchoolImportReadModel interface {
	// SchoolImport returns a school import job (problem NotFound when absent).
	SchoolImport(ctx context.Context, id uuid.UUID) (dto.SchoolImportJob, error)
}

// SisAdminReadModel reads connections, runs and run errors for platform staff (gateway nội bộ).
type SisAdminReadModel interface {
	Connections(ctx context.Context, providerKind, status string, after *page.Cursor, limit int) ([]dto.SisConnection, error)
	// ConnectionTenant / RunTenant resolve the tenant of a resource (System Admin bypass) to scope the read.
	ConnectionTenant(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
	RunTenant(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
	Runs(ctx context.Context, connectionID uuid.UUID, status string, after *page.Cursor, limit int) ([]dto.SyncRun, error)
	Run(ctx context.Context, id uuid.UUID) (dto.SyncRun, error)
	RunErrorPage(ctx context.Context, runID uuid.UUID, after *page.Cursor, limit int) ([]dto.SisRecordError, error)
}

// SisConnectionStats counts the live SIS connections of every tenant by status (getIntegrationOverview, F059-2):
// an aggregate only, read under the audited System Admin bypass.
type SisConnectionStats interface {
	ConnectionStatusCounts(ctx context.Context) (map[string]int, error)
}

// BootstrapReader builds the PlayerBootstrap of a student in the tenant of the scope (F013 T012): user,
// student, school (bilingual name, province), grade, tenant. Runs under the TenantScope of the
// chosen tenant; nothing from other modules (ADR-0074).
type BootstrapReader interface {
	Bootstrap(ctx context.Context, userID uuid.UUID) (dto.PlayerBootstrap, error)
}

// AuditFilter selects audit entries (F015 US2). Exactly one of TenantIDs (tenant or cross-tenant read) and
// PlatformOnly is set by the query; SchoolIDs limits a School Admin to the schools of their grants.
type AuditFilter struct {
	TenantIDs      []uuid.UUID
	PlatformOnly   bool
	SchoolIDs      []uuid.UUID // nil = every school of the tenants
	SchoolID       *uuid.UUID
	ActorID        *uuid.UUID
	Action         string
	ActionPrefixes []string // OR of "action = p OR action LIKE p.%" (F059-3)
	TargetType     string
	TargetID       string
	From, To       time.Time
	After          *page.Cursor // occurred_at (RFC 3339 nano) + audit_id, descending
	Limit          int
	NoModeration   bool // the tenant view never shows the moderation journal
}

// AuditReadModel reads audit.audit_logs with explicit tenant, time-range and soft conditions.
type AuditReadModel interface {
	// AuditLogs returns up to f.Limit+1 entries, newest first.
	AuditLogs(ctx context.Context, f AuditFilter) ([]dto.AuditLogEntry, error)
}

// StoredSettings is a settings JSON value with its version (0 = not configured).
type StoredSettings struct {
	Value     []byte
	Version   int64
	UpdatedAt *time.Time
	TenantID  uuid.UUID // owner tenant of a school
}

// SettingsReader reads platform, tenant and school settings (F015 US3/US4) in a READ ONLY session; found is
// false for an unknown or deleted tenant/school (and for a school outside the RLS tenant of the scope).
type SettingsReader interface {
	PlatformSetting(ctx context.Context, key string) (StoredSettings, error)
	TenantSettings(ctx context.Context, tenantID uuid.UUID) (s StoredSettings, found bool, err error)
	SchoolSettings(ctx context.Context, schoolID uuid.UUID) (s StoredSettings, found bool, err error)
}

// FeatureFlagReader reads the portal menu catalog and the feature flags (F015 US5); both are global (G).
type FeatureFlagReader interface {
	Catalog(ctx context.Context) (version string, items []settings.CatalogItem, err error)
	Flags(ctx context.Context) ([]settings.Flag, error)
}

// PlayTimeReader reads identity.daily_play_time (OQ-17, F013-AC-33) under the TenantScope of the caller.
type PlayTimeReader interface {
	// PlayedOn returns the time user played in tenant on day (0 when none).
	PlayedOn(ctx context.Context, tenant, user uuid.UUID, day settings.PlayDate) (time.Duration, error)
}

// ChatDirectPolicyReader reads the projected direct_message_enabled levels of a student (delta F112-7): the platform
// row and the common/tenant rows of tenant and the row of school (nil: no school), under the TenantScope of the caller.
type ChatDirectPolicyReader interface {
	ChatDirectLevels(ctx context.Context, tenant uuid.UUID, school *uuid.UUID) (settings.ChatDirectLevels, error)
}
