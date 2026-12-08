package ticket

import (
	"fmt"
	"sort"
	"sync"

	"caseflow/internal/kit"
)

// Store keeps tickets in memory.
type Store struct {
	mu      sync.RWMutex
	tickets map[string]Ticket
	seq     int
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{tickets: map[string]Ticket{}}
}

// Clear removes every ticket and restarts IDs from TCK-0001.
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tickets = map[string]Ticket{}
	s.seq = 0
}

// NextID returns a new, unused ticket ID.
func (s *Store) NextID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	return fmt.Sprintf("TCK-%04d", s.seq)
}

// Save adds or replaces a ticket.
func (s *Store) Save(t Ticket) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tickets[t.ID] = t
}

// Get returns the ticket with the given ID.
func (s *Store) Get(id string) (Ticket, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tickets[id]
	if !ok {
		return Ticket{}, kit.NotFound("ticket")
	}
	return t, nil
}

// List returns tickets matching f, oldest first.
func (s *Store) List(f Filter) []Ticket {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []Ticket{}
	for _, t := range s.tickets {
		if f.match(t) {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
