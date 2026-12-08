package alerts

import (
	"testing"

	"caseflow/internal/kit"
	"caseflow/internal/parcel"
	"caseflow/internal/ticket"
)

func TestRunnerOpensOneTicketPerAlertAndParcel(t *testing.T) {
	parcels := parcel.NewStore()
	parcels.Put(parcel.Parcel{Resi: "CF0001", Scans: []parcel.Scan{
		scan(parcel.StatusDeliveryFailed, 30), scan(parcel.StatusDeliveryFailed, 4),
	}})
	parcels.Put(parcel.Parcel{Resi: "CF0002", Scans: []parcel.Scan{scan(parcel.StatusAtHub, 2)}})

	clock := kit.FixedClock{T: now}
	tickets := ticket.NewService(ticket.NewStore(), clock)
	runner := NewRunner(parcels, tickets, clock, []Alert{FailedDelivery{}})

	first, err := runner.Run()
	if err != nil {
		t.Fatalf("first Run: %v", err)
	}
	if first.ParcelsChecked != 2 || len(first.Opened) != 1 {
		t.Fatalf("first run checked %d and opened %d, want 2 and 1", first.ParcelsChecked, len(first.Opened))
	}
	got := first.Opened[0]
	if got.Resi != "CF0001" || got.Category != "failed-delivery" || got.Source != ticket.SourceAuto {
		t.Errorf("unexpected ticket: %+v", got)
	}

	second, err := runner.Run()
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}
	if len(second.Opened) != 0 {
		t.Errorf("second run opened %d tickets, want 0 because one is already open", len(second.Opened))
	}
}
