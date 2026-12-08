package ticket

import "time"

// DueAt returns the SLA deadline for a ticket of priority p opened at createdAt.
func DueAt(p Priority, createdAt time.Time) time.Time {
	switch p {
	case PriorityHigh:
		return createdAt.Add(4 * time.Hour)
	case PriorityLow:
		return createdAt.Add(72 * time.Hour)
	default:
		return createdAt.Add(24 * time.Hour)
	}
}
