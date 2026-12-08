package parcel

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"

	"caseflow/internal/kit"
)

// Store keeps parcels in memory.
type Store struct {
	mu      sync.RWMutex
	parcels map[string]Parcel
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{parcels: map[string]Parcel{}}
}

// Put adds or replaces a parcel.
func (s *Store) Put(p Parcel) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.parcels[p.Resi] = p
}

// Clear removes every parcel.
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.parcels = map[string]Parcel{}
}

// Get returns the parcel with the given resi.
func (s *Store) Get(resi string) (Parcel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.parcels[resi]
	if !ok {
		return Parcel{}, kit.NotFound("parcel")
	}
	return p, nil
}

// All returns every parcel, sorted by resi.
func (s *Store) All() []Parcel {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Parcel, 0, len(s.parcels))
	for _, p := range s.parcels {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Resi < out[j].Resi })
	return out
}

// seedParcel is the format of data/parcels.json. Scan times are written
// as "hours ago" so the data looks fresh whenever it is loaded.
type seedParcel struct {
	Resi            string  `json:"resi"`
	WeightKg        float64 `json:"weight_kg"`
	CODAmountIDR    int64   `json:"cod_amount_idr"`
	CODCollectedIDR int64   `json:"cod_collected_idr"`
	Recipient       struct {
		Name    string `json:"name"`
		Phone   string `json:"phone"`
		Address string `json:"address"`
	} `json:"recipient"`
	Scans []struct {
		Status   Status  `json:"status"`
		Location string  `json:"location"`
		HoursAgo float64 `json:"hours_ago"`
	} `json:"scans"`
}

// LoadSeed reads parcels from a seed file, placing scans relative to clk.
func (s *Store) LoadSeed(path string, clk kit.Clock) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read parcel seed: %w", err)
	}
	var seeds []seedParcel
	if err := json.Unmarshal(raw, &seeds); err != nil {
		return fmt.Errorf("parse parcel seed: %w", err)
	}
	now := clk.Now()
	for _, sp := range seeds {
		p := Parcel{
			Resi:            sp.Resi,
			WeightKg:        sp.WeightKg,
			CODAmountIDR:    sp.CODAmountIDR,
			CODCollectedIDR: sp.CODCollectedIDR,
			Recipient:       Recipient{Name: sp.Recipient.Name, Phone: sp.Recipient.Phone, Address: sp.Recipient.Address},
		}
		for _, sc := range sp.Scans {
			p.Scans = append(p.Scans, Scan{
				Status:    sc.Status,
				Location:  sc.Location,
				ScannedAt: now.Add(-time.Duration(sc.HoursAgo * float64(time.Hour))),
			})
		}
		s.Put(p)
	}
	return nil
}
