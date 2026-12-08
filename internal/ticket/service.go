package ticket

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"caseflow/internal/kit"
)

// Service holds the ticket business rules.
type Service struct {
	store *Store
	clock kit.Clock
}

// NewService returns a ticket service.
func NewService(store *Store, clock kit.Clock) *Service {
	return &Service{store: store, clock: clock}
}

// Open validates a draft and opens a ticket from it.
func (s *Service) Open(d Draft) (Ticket, error) {
	if strings.TrimSpace(d.Resi) == "" {
		return Ticket{}, kit.Invalid("resi", "required")
	}
	if strings.TrimSpace(d.Category) == "" {
		return Ticket{}, kit.Invalid("category", "required")
	}
	if strings.TrimSpace(d.Summary) == "" {
		return Ticket{}, kit.Invalid("summary", "required")
	}
	if !d.Priority.Valid() {
		return Ticket{}, kit.Invalid("priority", "must be LOW, NORMAL or HIGH")
	}
	if d.Source == "" {
		d.Source = SourceCustomer
	}
	now := s.clock.Now()
	t := Ticket{
		ID:        s.store.NextID(),
		Resi:      d.Resi,
		Category:  d.Category,
		Priority:  d.Priority,
		Status:    StatusOpen,
		Source:    d.Source,
		Summary:   d.Summary,
		CreatedAt: now,
		DueAt:     DueAt(d.Priority, now),
	}
	s.store.Save(t)
	return t, nil
}

// Get returns one ticket.
func (s *Service) Get(id string) (Ticket, error) {
	return s.store.Get(id)
}

// List returns the tickets matching f.
func (s *Service) List(f Filter) []Ticket {
	return s.store.List(f)
}

// HasOpen reports whether resi already has an open ticket in category.
func (s *Service) HasOpen(resi, category string) bool {
	return len(s.store.List(Filter{Status: StatusOpen, Resi: resi, Category: category})) > 0
}

// Resolve closes an open ticket.
func (s *Service) Resolve(id string) (Ticket, error) {
	t, err := s.store.Get(id)
	if err != nil {
		return Ticket{}, err
	}
	if t.Status == StatusResolved {
		return Ticket{}, kit.Conflict("ticket is already resolved")
	}
	now := s.clock.Now()
	t.Status = StatusResolved
	t.ResolvedAt = &now
	s.store.Save(t)
	return t, nil
}

// LoadSeed opens one customer ticket for each draft in a seed file.
func (s *Service) LoadSeed(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read ticket seed: %w", err)
	}
	var drafts []Draft
	if err := json.Unmarshal(raw, &drafts); err != nil {
		return fmt.Errorf("parse ticket seed: %w", err)
	}
	for _, d := range drafts {
		d.Source = SourceCustomer
		if _, err := s.Open(d); err != nil {
			return fmt.Errorf("open seed ticket for %s: %w", d.Resi, err)
		}
	}
	return nil
}
