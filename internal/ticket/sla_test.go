package ticket

import (
	"testing"
	"time"
)

func TestDueAt(t *testing.T) {
	created := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		priority Priority
		want     time.Time
	}{
		{name: "high priority gets four hours", priority: PriorityHigh, want: created.Add(4 * time.Hour)},
		{name: "low priority gets three days", priority: PriorityLow, want: created.Add(72 * time.Hour)},
		{name: "normal priority gets one day", priority: PriorityNormal, want: created.Add(24 * time.Hour)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DueAt(tt.priority, created); !got.Equal(tt.want) {
				t.Errorf("DueAt(%s) = %v, want %v", tt.priority, got, tt.want)
			}
		})
	}
}
