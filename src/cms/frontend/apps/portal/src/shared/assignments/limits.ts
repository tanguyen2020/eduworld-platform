// Input limit of the shared AssignToTenantsDialog (ADR-0041, AGENTS R28/R33): copied from
// specs/openapi/eduworld-api.v1.yaml; LIMITS.assignTenantIds of workspace D reuses it and its limits.test.ts fails when
// the value drifts from the spec.

/** TenantAssignmentRequest.tenant_ids maxItems. */
export const ASSIGN_TENANT_IDS_LIMIT = { source: 'components.schemas.TenantAssignmentRequest.properties.tenant_ids', maxItems: 100 } as const;
