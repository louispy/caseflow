package alerts

import (
	"strings"
	"testing"
	"time"

	"caseflow/internal/parcel"
	"caseflow/internal/ticket"
)

var now = time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)

func scan(status parcel.Status, hoursAgo float64) parcel.Scan {
	return parcel.Scan{
		Status:    status,
		Location:  "Hub Test",
		ScannedAt: now.Add(-time.Duration(hoursAgo * float64(time.Hour))),
	}
}

func TestFailedDelivery(t *testing.T) {
	tests := []struct {
		name         string
		scans        []parcel.Scan
		wantTicket   bool
		wantPriority ticket.Priority
	}{
		{
			name:  "one failure opens no ticket",
			scans: []parcel.Scan{scan(parcel.StatusOutForDelivery, 5), scan(parcel.StatusDeliveryFailed, 4)},
		},
		{
			name: "two failures open a normal ticket",
			scans: []parcel.Scan{
				scan(parcel.StatusDeliveryFailed, 30), scan(parcel.StatusOutForDelivery, 6), scan(parcel.StatusDeliveryFailed, 4),
			},
			wantTicket: true, wantPriority: ticket.PriorityNormal,
		},
		{
			name: "three failures open a high ticket",
			scans: []parcel.Scan{
				scan(parcel.StatusDeliveryFailed, 50), scan(parcel.StatusDeliveryFailed, 30), scan(parcel.StatusDeliveryFailed, 4),
			},
			wantTicket: true, wantPriority: ticket.PriorityHigh,
		},
		{
			name: "delivered parcel never opens a ticket",
			scans: []parcel.Scan{
				scan(parcel.StatusDeliveryFailed, 50), scan(parcel.StatusDeliveryFailed, 30), scan(parcel.StatusDelivered, 4),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := parcel.Parcel{
				Resi:      "CF0001",
				Recipient: parcel.Recipient{Name: "Test Person", Phone: "080000000000", Address: "1 Test Street"},
				Scans:     tt.scans,
			}
			d, found := FailedDelivery{}.Inspect(p, now)
			if found != tt.wantTicket {
				t.Fatalf("found = %v, want %v", found, tt.wantTicket)
			}
			if !found {
				return
			}
			if d.Priority != tt.wantPriority {
				t.Errorf("priority = %s, want %s", d.Priority, tt.wantPriority)
			}
			for _, pii := range []string{"Test Person", "080000000000", "1 Test Street"} {
				if strings.Contains(d.Summary, pii) {
					t.Errorf("summary contains recipient data %q", pii)
				}
			}
		})
	}
}
