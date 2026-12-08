package alerts

import (
	"fmt"

	"caseflow/internal/kit"
	"caseflow/internal/parcel"
	"caseflow/internal/ticket"
)

// Runner runs every alert on every parcel and opens tickets.
type Runner struct {
	parcels *parcel.Store
	tickets *ticket.Service
	clock   kit.Clock
	alerts  []Alert
}

// NewRunner returns a runner for the given alerts.
func NewRunner(parcels *parcel.Store, tickets *ticket.Service, clock kit.Clock, alerts []Alert) *Runner {
	return &Runner{parcels: parcels, tickets: tickets, clock: clock, alerts: alerts}
}

// Result is what one run did.
type Result struct {
	ParcelsChecked int             `json:"parcels_checked"`
	Opened         []ticket.Ticket `json:"opened"`
}

// Run looks at all parcels once and opens a ticket for each problem found.
// A parcel that already has an open ticket from an alert is skipped for
// that alert.
func (r *Runner) Run() (Result, error) {
	now := r.clock.Now()
	all := r.parcels.All()
	res := Result{ParcelsChecked: len(all), Opened: []ticket.Ticket{}}
	for _, p := range all {
		for _, a := range r.alerts {
			d, found := a.Inspect(p, now)
			if !found || r.tickets.HasOpen(p.Resi, a.Name()) {
				continue
			}
			d.Resi = p.Resi
			d.Category = a.Name()
			d.Source = ticket.SourceAuto
			t, err := r.tickets.Open(d)
			if err != nil {
				return res, fmt.Errorf("alert %s on %s: %w", a.Name(), p.Resi, err)
			}
			res.Opened = append(res.Opened, t)
		}
	}
	return res, nil
}

// Names returns the names of the runner's alerts.
func (r *Runner) Names() []string {
	names := make([]string, 0, len(r.alerts))
	for _, a := range r.alerts {
		names = append(names, a.Name())
	}
	return names
}
