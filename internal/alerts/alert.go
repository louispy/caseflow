// Package alerts finds problem parcels and opens a CS ticket for each one
// automatically, before the customer has to call.
package alerts

import (
	"time"

	"caseflow/internal/parcel"
	"caseflow/internal/ticket"
)

// Alert looks for one kind of problem in a parcel.
//
// Name is kebab-case and becomes the ticket category. Inspect returns a
// ticket draft (priority and summary) and true when the parcel has the
// problem. The runner fills in the resi, category and source, and skips
// parcels that already have an open ticket from this alert.
type Alert interface {
	Name() string
	Inspect(p parcel.Parcel, now time.Time) (ticket.Draft, bool)
}
