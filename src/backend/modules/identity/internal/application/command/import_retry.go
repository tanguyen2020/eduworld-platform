package command

import (
	"errors"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// Retries of the CSV import jobs csv_import (createSisImport) and school_import (importSchools), SIS_INTEGRATION §4.3
// [Confirmed — owner "chốt hết", 2026-12-07]. Each attempt is its own IDENTITY_SIS_JOBS message (Nats-Msg-Id
// import:<id>:<attempt>, school-import:<id>:<attempt>): JetStream drops a duplicate of the same attempt, a new attempt is
// always accepted, and the handler ignores a message of an attempt other than the one stored on the row (fencing).
const (
	// ImportMaxAttempts (import_job_max_attempts): attempts of one import whose step fails transiently (object
	// storage, clamd, database); a failure of the last attempt ends the import failed with ImportScannerUnavailable or
	// ImportTemporarilyUnavailable instead of waiting for a timeout.
	ImportMaxAttempts = 5
	// ImportRetryBase and ImportRetryMax (import_job_retry_backoff): attempt n+1 is queued ImportRetryBase·2^(n-1)
	// after attempt n failed, at most ImportRetryMax (30 s, 1, 2, 4 min: the last attempt starts ≈ 7.5 min after the
	// first, well within school_import_queued_ttl).
	ImportRetryBase = 30 * time.Second
	ImportRetryMax  = 5 * time.Minute
	// ImportQueuedTTL and ImportRunTimeout (school_import_queued_ttl / school_import_run_timeout, both import kinds):
	// an import still queued this long after its creation (every publish failed), or claimed by a worker (running,
	// validating, applying) without finishing for this long, ends failed "timeout".
	ImportQueuedTTL  = SchoolImportQueuedTTL
	ImportRunTimeout = SchoolImportRunTimeout

	// ImportScannerUnavailable: clamd could not scan the file in any attempt; the file is never read (fail closed).
	ImportScannerUnavailable = "scanner_unavailable"
	// ImportTemporarilyUnavailable: object storage or the database failed in every attempt.
	ImportTemporarilyUnavailable = "temporarily_unavailable"
)

// ImportRetryDelay is the wait before the attempt that follows failed attempt n (n >= 1).
func ImportRetryDelay(failed int) time.Duration {
	if failed < 1 {
		return 0
	}
	d := ImportRetryBase
	for i := 1; i < failed && d < ImportRetryMax; i++ {
		d *= 2
	}
	return min(d, ImportRetryMax)
}

// jobAttempt normalises the attempt of a message: a message queued before attempts existed (no attempt) is attempt 1.
func jobAttempt(a int) int {
	return max(a, 1)
}

// scanError marks a failure of the malware scanner (not a verdict): the import is retried, never read unscanned.
type scanError struct{ err error }

func (e scanError) Error() string { return "malware scan: " + e.err.Error() }
func (e scanError) Unwrap() error { return e.err }

// importFailureCode is the failure code of an import whose last attempt failed with err.
func importFailureCode(err error) string {
	var se scanError
	if errors.As(err, &se) {
		return ImportScannerUnavailable
	}
	return ImportTemporarilyUnavailable
}

// permanentRunError reports a refusal of the import pipeline that another attempt cannot change (the connection or
// the school is no longer valid), as opposed to a transient failure.
func permanentRunError(err error) bool {
	var pe *problem.Error
	if !errors.As(err, &pe) || pe.Retryable {
		return false
	}
	switch pe.Code {
	case problem.ValidationFailed, problem.NotFound, problem.PermissionDenied:
		return true
	}
	return false
}

// versionMismatch reports an optimistic-lock conflict (another delivery changed the row first).
func versionMismatch(err error) bool {
	var pe *problem.Error
	return errors.As(err, &pe) && pe.Code == problem.VersionMismatch
}
