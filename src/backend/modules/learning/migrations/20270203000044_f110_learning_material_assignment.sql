-- F110 / ADR-0029 — platform learning materials are assignable to tenants. Applied by `migrate --module=learning` as
-- learning_migrator. Expand only (AGENTS R12): the CHECK of infra.tenant_resource_assignments gains 'learning_material'.
--
-- The content_read policies of content.learning_materials / learning_material_versions (f024_content_types) let a tenant
-- read a platform material through an assignment with resource_type 'learning_material', and the facade
-- applyTenantAssignments accepts that type (contentmodel.ResourceLearningMaterial), but tra_resource_type_ck (last set by
-- adr0095_drop_class_course) never listed it: assigning a platform material failed with 409 CONFLICT, so the clue cards of
-- an interdependent step (getLearningMaterialRenders, F103/F110) could never render for a tenant. No row changes.
ALTER TABLE infra.tenant_resource_assignments DROP CONSTRAINT tra_resource_type_ck;
ALTER TABLE infra.tenant_resource_assignments
  ADD CONSTRAINT tra_resource_type_ck CHECK (resource_type IN ('curriculum','lesson','learning_material','question','question_set',
    'assessment_blueprint','media','assignment','activity'));
