// Package parcel is a read-only view of parcels and their scan history.
// Caseflow does not own parcel data: it receives it from the tracking feed
// (here, a seed file) and uses it to open and enrich tickets.
package parcel

import "time"

// Status is where a parcel is in its journey.
type Status string

const (
	StatusPickedUp       Status = "PICKED_UP"
	StatusAtHub          Status = "AT_HUB"
	StatusInTransit      Status = "IN_TRANSIT"
	StatusOutForDelivery Status = "OUT_FOR_DELIVERY"
	StatusDeliveryFailed Status = "DELIVERY_FAILED"
	StatusDelivered      Status = "DELIVERED"
	StatusReturned       Status = "RETURNED"
)

// Final reports whether the parcel's journey has ended.
func (s Status) Final() bool {
	return s == StatusDelivered || s == StatusReturned
}

// Scan is one scan of a parcel at a location.
type Scan struct {
	Status    Status    `json:"status"`
	Location  string    `json:"location"`
	ScannedAt time.Time `json:"scanned_at"`
}

// Recipient is personal data. It stays inside this package's structs:
// it is never serialized, logged, or copied into a ticket.
type Recipient struct {
	Name    string
	Phone   string
	Address string
}

// Parcel is a shipment identified by its resi (airway bill number).
type Parcel struct {
	Resi            string    `json:"resi"`
	WeightKg        float64   `json:"weight_kg"`
	CODAmountIDR    int64     `json:"cod_amount_idr"`
	CODCollectedIDR int64     `json:"cod_collected_idr"`
	Recipient       Recipient `json:"-"`
	Scans           []Scan    `json:"scans"`
}

// LastScan returns the most recent scan, or false if there is none.
func (p Parcel) LastScan() (Scan, bool) {
	if len(p.Scans) == 0 {
		return Scan{}, false
	}
	last := p.Scans[0]
	for _, s := range p.Scans[1:] {
		if s.ScannedAt.After(last.ScannedAt) {
			last = s
		}
	}
	return last, true
}

// Status is the status of the most recent scan.
func (p Parcel) Status() Status {
	last, ok := p.LastScan()
	if !ok {
		return ""
	}
	return last.Status
}

// CountScans returns how many scans have the given status.
func (p Parcel) CountScans(status Status) int {
	n := 0
	for _, s := range p.Scans {
		if s.Status == status {
			n++
		}
	}
	return n
}
