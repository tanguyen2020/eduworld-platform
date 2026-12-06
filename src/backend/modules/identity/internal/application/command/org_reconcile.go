package command

import (
	"context"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// ReconcileJobName is the job of the nightly Organization membership reconciliation (profile jobs).
const ReconcileJobName = "org-membership-reconcile"

// IssueUnexpectedOrgMember is the reconciliation issue of an Organization member without an EduWorld
// membership (F010-AC-22, ACCOUNT_PROVISIONING §2: security warning, the member may have been added by hand).
const IssueUnexpectedOrgMember = "unexpected_org_member"

// ReconcileReport summarizes one run.
type ReconcileReport struct {
	Tenants int
	Removed int
}

// ReconcileOrganizationsHandler removes Organization members without an EduWorld membership (F010-AC-22).
type ReconcileOrganizationsHandler interface {
	Handle(ctx context.Context) (ReconcileReport, error)
}

// ReconcileOrganizations implements ReconcileOrganizationsHandler. Each removal is recorded in one transaction
// of the tenant (scope of the tenant row, never user input): an unexpected_org_member issue in
// sis.reconciliation_issues (screen "Xung đột đồng bộ"), the event sis.reconciliation_issue_raised and the audits
// org_member.removed and reconciliation_issue.raised.
type ReconcileOrganizations struct {
	Reader read.OrgMembershipReader
	KC     port.KeycloakAdmin
	UoW    write.UnitOfWork
	Issues write.ReconciliationIssueWriter
	Events write.EventPublisher
	Audit  write.Auditor
}

// Handle runs one reconciliation over every tenant with an Organization.
func (h ReconcileOrganizations) Handle(ctx context.Context) (rep ReconcileReport, err error) {
	ctx, done := observability.UseCase(ctx, "identity.command.ReconcileOrganizations")
	defer func() { done(err) }()
	sc, err := authz.SystemPlatformScope(ReconcileJobName)
	if err != nil {
		return rep, err
	}
	ctx = tenancy.WithScope(ctx, sc)
	tenants, err := h.Reader.TenantOrgs(ctx)
	if err != nil {
		return rep, err
	}
	for _, t := range tenants {
		if t.OrgID == nil {
			continue
		}
		rep.Tenants++
		expected, err := h.Reader.ExpectedMembers(ctx, t.TenantID)
		if err != nil {
			return rep, err
		}
		members, err := h.KC.ListOrganizationMembers(ctx, t.OrgID.String())
		if err != nil {
			return rep, err
		}
		tsc, err := authz.EventScope(t.TenantID)
		if err != nil {
			return rep, err
		}
		for _, m := range members {
			if expected[m.ID] {
				continue
			}
			if err := h.KC.RemoveOrganizationMember(ctx, t.OrgID.String(), m.ID); err != nil {
				return rep, err
			}
			rep.Removed++
			if err := h.UoW.Do(tenancy.WithScope(ctx, tsc), func(ctx context.Context) error {
				return h.raise(ctx, t, m.ID)
			}); err != nil {
				return rep, err
			}
		}
	}
	return rep, nil
}

// raise records the issue, its event and the audits of one removed member (inside the tenant transaction).
func (h ReconcileOrganizations) raise(ctx context.Context, t read.TenantOrg, kcUserID string) error {
	refs := map[string]any{"organization_id": t.OrgID.String(), "keycloak_user_id": kcUserID}
	id, err := h.Issues.RaiseIssue(ctx, write.Issue{Type: IssueUnexpectedOrgMember, Refs: refs})
	if err != nil {
		return err
	}
	tenantID := t.TenantID
	if err := h.Events.Publish(ctx, write.Event{Type: "sis.reconciliation_issue_raised", SubjectType: "reconciliation_issue", SubjectID: id.String(),
		TenantID: &tenantID, Payload: map[string]any{"issue_id": id.String(), "kind": IssueUnexpectedOrgMember, "school_id": nil, "sis_connection_id": nil}}); err != nil {
		return err
	}
	meta := map[string]any{"tenant_id": t.TenantID.String(), "organization_id": t.OrgID.String(), "keycloak_user_id": kcUserID,
		"issue_type": IssueUnexpectedOrgMember, "issue_id": id.String()}
	if err := h.Audit.Record(ctx, audit.Event{Action: "org_member.removed", TargetType: "keycloak_user", TargetID: kcUserID,
		Result: audit.ResultSuccess, Reason: IssueUnexpectedOrgMember, Metadata: meta}); err != nil {
		return err
	}
	return h.Audit.Record(ctx, audit.Event{Action: "reconciliation_issue.raised", TargetType: "reconciliation_issue", TargetID: id.String(),
		Result: audit.ResultSuccess, Metadata: meta})
}
