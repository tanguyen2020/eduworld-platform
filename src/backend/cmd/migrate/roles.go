package main

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Cluster roles are created only by deploy/postgres/init/02-roles.sh (idempotent, run as superuser); migrations only
// GRANT to them because <module>_migrator has no CREATEROLE. Postgres runs that script only when the cluster is first
// initialised, so a release that adds a role (identity_membership_reader, learning_search_reader) would fail halfway
// through a migration on every existing cluster. The preflight below checks the roles before any migration applies
// (DEPLOYMENT §12, DATABASE_DESIGN §1.1).
//
// requiredRoles is the closed list of cluster roles each module's migrations reference (GRANT/REVOKE grantees,
// OWNER TO, FOR ROLE, CREATE POLICY ... TO). TestRequiredRolesMatchMigrationsAndRoleScript keeps it in step with
// the migration files and with 02-roles.sh: a new role in a migration fails CI until it is listed here and created
// by the script.
var requiredRoles = map[string][]string{
	"identity": {
		"identity_app", "identity_membership_reader", "identity_migrator", "identity_partition_admin",
		"identity_platform", "identity_readonly", "identity_relay",
	},
	"learning": {
		"learning_app", "learning_dashboard", "learning_migrator", "learning_partition_admin", "learning_platform",
		"learning_readonly", "learning_relay", "learning_search_reader",
	},
	"game": {
		"game_app", "game_dashboard", "game_migrator", "game_partition_admin", "game_platform", "game_readonly",
		"game_relay",
	},
	"competition": {
		"competition_app", "competition_migrator", "competition_partition_admin", "competition_platform",
		"competition_readonly", "competition_relay",
	},
	"chat": {
		"chat_app", "chat_migrator", "chat_partition_admin", "chat_platform", "chat_purger", "chat_readonly",
		"chat_relay",
	},
}

// requiredMemberships lists, per module, the roles <module>_migrator must be a member of: its migrations hand a
// SECURITY DEFINER function over to them (ALTER FUNCTION ... OWNER TO). 02-roles.sh grants the membership.
var requiredMemberships = map[string][]string{
	"identity": {"identity_membership_reader"},
	"learning": {"learning_search_reader"},
}

// roleBootstrapHint is the remedy every preflight failure names.
const roleBootstrapHint = "run deploy/postgres/init/02-roles.sh (idempotent) as superuser first, then rerun migrate " +
	"(DEPLOYMENT §12)"

// membership is one required "member is a member of role" edge.
type membership struct{ Member, Role string }

// roleState is what the preflight reads from the cluster: required roles that do not exist and required memberships
// that are not granted.
type roleState struct {
	Missing   []string
	NotMember []membership
}

// roleLookup reads the role state of the cluster behind dsn (lookupRoles in production, a fake in unit tests).
type roleLookup func(ctx context.Context, dsn string, roles []string, members []membership) (roleState, error)

// clusterRequirements returns every required role and membership of every module. Roles are cluster-wide and every
// module database lives on the one cluster (ADR-0074 §4), so the first migrate job of a release (identity) already
// fails when a role of a later module is missing, and no module database is migrated in a release whose role
// bootstrap was skipped.
func clusterRequirements() ([]string, []membership) {
	seen := map[string]bool{}
	var roles []string
	var members []membership
	for _, m := range Modules {
		for _, r := range requiredRoles[m] {
			if !seen[r] {
				seen[r] = true
				roles = append(roles, r)
			}
		}
		for _, r := range requiredMemberships[m] {
			members = append(members, membership{Member: m + "_migrator", Role: r})
		}
	}
	sort.Strings(roles)
	return roles, members
}

// preflightRoles checks the cluster roles before anything is applied for module; the error names every missing role
// or membership and the bootstrap script.
func preflightRoles(ctx context.Context, module, dsn string, lookup roleLookup) error {
	roles, members := clusterRequirements()
	st, err := lookup(ctx, dsn, roles, members)
	if err != nil {
		return fmt.Errorf("%s: role preflight: %w", module, err)
	}
	return roleStateError(module, st)
}

// roleStateError formats a failed preflight; nil when nothing is missing.
func roleStateError(module string, st roleState) error {
	if len(st.Missing) == 0 && len(st.NotMember) == 0 {
		return nil
	}
	var parts []string
	if len(st.Missing) > 0 {
		m := append([]string(nil), st.Missing...)
		sort.Strings(m)
		parts = append(parts, "missing cluster roles: "+strings.Join(m, ", "))
	}
	if len(st.NotMember) > 0 {
		m := make([]string, 0, len(st.NotMember))
		for _, e := range st.NotMember {
			m = append(m, e.Member+" in "+e.Role)
		}
		sort.Strings(m)
		parts = append(parts, "missing role memberships: "+strings.Join(m, ", "))
	}
	return fmt.Errorf("%s: role preflight failed, nothing applied: %s; %s", module, strings.Join(parts, "; "),
		roleBootstrapHint)
}

// lookupRoles queries pg_roles (readable by every role) over the module migrator's connection.
func lookupRoles(ctx context.Context, dsn string, roles []string, members []membership) (roleState, error) {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return roleState{}, err
	}
	defer func() { _ = conn.Close(ctx) }()
	var st roleState
	if err := conn.QueryRow(ctx,
		`SELECT coalesce(array_agg(r ORDER BY r), '{}') FROM unnest($1::text[]) AS r
		 WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = r)`, roles).Scan(&st.Missing); err != nil {
		return roleState{}, fmt.Errorf("read pg_roles: %w", err)
	}
	if len(members) == 0 {
		return st, nil
	}
	mem, rol := make([]string, len(members)), make([]string, len(members))
	for i, e := range members {
		mem[i], rol[i] = e.Member, e.Role
	}
	// Only pairs whose two roles exist are tested (the joins): a missing role is already reported above.
	rows, err := conn.Query(ctx,
		`SELECT m.rolname::text, r.rolname::text
		 FROM unnest($1::text[], $2::text[]) AS e(member, role)
		 JOIN pg_roles m ON m.rolname = e.member
		 JOIN pg_roles r ON r.rolname = e.role
		 WHERE NOT pg_has_role(m.oid, r.oid, 'MEMBER')
		 ORDER BY 1, 2`, mem, rol)
	if err != nil {
		return roleState{}, fmt.Errorf("read role membership: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var e membership
		if err := rows.Scan(&e.Member, &e.Role); err != nil {
			return roleState{}, fmt.Errorf("read role membership: %w", err)
		}
		st.NotMember = append(st.NotMember, e)
	}
	if err := rows.Err(); err != nil {
		return roleState{}, fmt.Errorf("read role membership: %w", err)
	}
	return st, nil
}
