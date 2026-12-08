// Package seed loads Caseflow's demo data and can reset it to the start.
package seed

import (
	"fmt"
	"path/filepath"
	"sync"

	"caseflow/internal/kit"
	"caseflow/internal/parcel"
	"caseflow/internal/ticket"
)

// Seed knows where the demo data lives and which stores to fill.
type Seed struct {
	mu          sync.Mutex
	dir         string
	clock       kit.Clock
	parcels     *parcel.Store
	ticketStore *ticket.Store
	tickets     *ticket.Service
}

// New returns a Seed that reads parcels.json and tickets.json from dir.
func New(dir string, clock kit.Clock, parcels *parcel.Store, ticketStore *ticket.Store, tickets *ticket.Service) *Seed {
	return &Seed{dir: dir, clock: clock, parcels: parcels, ticketStore: ticketStore, tickets: tickets}
}

// Load empties both stores and loads the demo data again. Scan times are
// recalculated from now, so parcels look exactly as they did at startup.
func (s *Seed) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.parcels.Clear()
	s.ticketStore.Clear()
	if err := s.parcels.LoadSeed(filepath.Join(s.dir, "parcels.json"), s.clock); err != nil {
		return fmt.Errorf("load parcels: %w", err)
	}
	if err := s.tickets.LoadSeed(filepath.Join(s.dir, "tickets.json")); err != nil {
		return fmt.Errorf("load tickets: %w", err)
	}
	return nil
}
