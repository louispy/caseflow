package parcel

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)

func TestStatusIsLatestScan(t *testing.T) {
	tests := []struct {
		name  string
		scans []Scan
		want  Status
	}{
		{name: "no scans has no status", scans: nil, want: ""},
		{name: "single scan", scans: []Scan{{Status: StatusPickedUp, ScannedAt: t0}}, want: StatusPickedUp},
		{
			name: "latest scan wins even when listed first",
			scans: []Scan{
				{Status: StatusAtHub, ScannedAt: t0.Add(5 * time.Hour)},
				{Status: StatusPickedUp, ScannedAt: t0},
			},
			want: StatusAtHub,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (Parcel{Scans: tt.scans}).Status(); got != tt.want {
				t.Errorf("Status() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParcelJSONNeverContainsRecipient(t *testing.T) {
	p := Parcel{
		Resi:      "CF0001",
		Recipient: Recipient{Name: "Test Person", Phone: "080000000000", Address: "1 Test Street"},
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, pii := range []string{"Test Person", "080000000000", "1 Test Street"} {
		if strings.Contains(string(raw), pii) {
			t.Errorf("JSON contains recipient data %q", pii)
		}
	}
}
