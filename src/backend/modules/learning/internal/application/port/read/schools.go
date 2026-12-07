package read

import (
	"context"

	"github.com/google/uuid"
)

// SchoolDirectory reads the learning projection of the identity schools (ref.schools; R13: never the identity database).
// The operations taking a school_id check it: a tenant-wide grant covers every school id, so only the projection tells a
// school of another tenant apart (404 NOT_FOUND, F043-AC-15, F044-AC-10).
type SchoolDirectory interface {
	// SchoolOfTenant reports whether schoolID is a school of the session tenant.
	SchoolOfTenant(ctx context.Context, schoolID uuid.UUID) (bool, error)
}
