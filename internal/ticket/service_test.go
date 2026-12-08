package ticket

import (
	"errors"
	"testing"
	"time"

	"caseflow/internal/kit"
)

var now = time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)

func newTestService() *Service {
	return NewService(NewStore(), kit.FixedClock{T: now})
}

func validDraft() Draft {
	return Draft{Resi: "CF0001", Category: "late-delivery", Priority: PriorityNormal, Summary: "Customer asks where the parcel is"}
}

func TestOpen(t *testing.T) {
	tests := []struct {
		name      string
		edit      func(*Draft)
		wantField string // empty means the draft is valid
	}{
		{name: "valid draft opens a ticket", edit: func(*Draft) {}},
		{name: "missing resi is rejected", edit: func(d *Draft) { d.Resi = " " }, wantField: "resi"},
		{name: "missing category is rejected", edit: func(d *Draft) { d.Category = "" }, wantField: "category"},
		{name: "missing summary is rejected", edit: func(d *Draft) { d.Summary = "" }, wantField: "summary"},
		{name: "unknown priority is rejected", edit: func(d *Draft) { d.Priority = "URGENT" }, wantField: "priority"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := validDraft()
			tt.edit(&d)
			got, err := newTestService().Open(d)

			if tt.wantField != "" {
				var apiErr *kit.Error
				if !errors.As(err, &apiErr) || apiErr.Code != "invalid" {
					t.Fatalf("err = %v, want an invalid error for %s", err, tt.wantField)
				}
				return
			}
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			if got.Status != StatusOpen || got.Source != SourceCustomer || !got.CreatedAt.Equal(now) {
				t.Errorf("unexpected ticket: %+v", got)
			}
		})
	}
}

func TestResolveTwiceConflicts(t *testing.T) {
	svc := newTestService()
	tk, err := svc.Open(validDraft())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := svc.Resolve(tk.ID); err != nil {
		t.Fatalf("first Resolve: %v", err)
	}
	_, err = svc.Resolve(tk.ID)
	var apiErr *kit.Error
	if !errors.As(err, &apiErr) || apiErr.Code != "conflict" {
		t.Errorf("second Resolve err = %v, want conflict", err)
	}
}

func TestHasOpen(t *testing.T) {
	svc := newTestService()
	tk, _ := svc.Open(validDraft())

	if !svc.HasOpen("CF0001", "late-delivery") {
		t.Error("HasOpen = false for an open ticket")
	}
	if svc.HasOpen("CF0001", "cod-mismatch") {
		t.Error("HasOpen = true for a different category")
	}
	_, _ = svc.Resolve(tk.ID)
	if svc.HasOpen("CF0001", "late-delivery") {
		t.Error("HasOpen = true after the ticket was resolved")
	}
}
