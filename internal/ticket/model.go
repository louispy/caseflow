// Package ticket is the core of Caseflow: customer-service tickets,
// their priority, and their SLA deadline.
package ticket

import "time"

// Priority decides how fast CS must act on a ticket.
type Priority string

const (
	PriorityLow    Priority = "LOW"
	PriorityNormal Priority = "NORMAL"
	PriorityHigh   Priority = "HIGH"
)

// Valid reports whether p is a known priority.
func (p Priority) Valid() bool {
	return p == PriorityLow || p == PriorityNormal || p == PriorityHigh
}

// Status is whether a ticket still needs work.
type Status string

const (
	StatusOpen     Status = "OPEN"
	StatusResolved Status = "RESOLVED"
)

// Source says who opened the ticket.
type Source string

const (
	SourceCustomer Source = "customer" // opened through the API by a CS agent
	SourceAuto     Source = "auto"     // opened automatically by an alert
)

// Ticket is one customer-service case.
type Ticket struct {
	ID         string     `json:"id"`
	Resi       string     `json:"resi"`
	Category   string     `json:"category"`
	Priority   Priority   `json:"priority"`
	Status     Status     `json:"status"`
	Source     Source     `json:"source"`
	Summary    string     `json:"summary"`
	CreatedAt  time.Time  `json:"created_at"`
	DueAt      time.Time  `json:"due_at"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
}

// Draft is what is needed to open a ticket. The service fills in the rest.
type Draft struct {
	Resi     string   `json:"resi"`
	Category string   `json:"category"`
	Priority Priority `json:"priority"`
	Summary  string   `json:"summary"`
	Source   Source   `json:"-"`
}

// Filter narrows a ticket list. Empty fields match everything.
type Filter struct {
	Status   Status
	Resi     string
	Category string
}

func (f Filter) match(t Ticket) bool {
	return (f.Status == "" || t.Status == f.Status) &&
		(f.Resi == "" || t.Resi == f.Resi) &&
		(f.Category == "" || t.Category == f.Category)
}
