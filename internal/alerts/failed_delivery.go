package alerts

import (
	"fmt"
	"time"

	"caseflow/internal/parcel"
	"caseflow/internal/ticket"
)

// FailedDelivery opens a ticket when a courier has failed to deliver a
// parcel more than once, so CS can contact the customer before a third try.
type FailedDelivery struct{}

// Name implements Alert.
func (FailedDelivery) Name() string { return "failed-delivery" }

// Inspect implements Alert.
func (FailedDelivery) Inspect(p parcel.Parcel, _ time.Time) (ticket.Draft, bool) {
	if p.Status().Final() {
		return ticket.Draft{}, false
	}
	failures := p.CountScans(parcel.StatusDeliveryFailed)
	if failures < 2 {
		return ticket.Draft{}, false
	}
	priority := ticket.PriorityNormal
	if failures >= 3 {
		priority = ticket.PriorityHigh
	}
	last, _ := p.LastScan()
	return ticket.Draft{
		Priority: priority,
		Summary:  fmt.Sprintf("Delivery failed %d times. Last scan: %s at %s.", failures, last.Status, last.Location),
	}, true
}
