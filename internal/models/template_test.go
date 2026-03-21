package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDummyEntityBeforeCreateAssignsIDAndNormalizesUTC(t *testing.T) {
	local := time.FixedZone("UTC+2", 2*60*60)
	start := time.Date(2026, 1, 2, 10, 30, 0, 0, local)
	created := time.Date(2026, 1, 2, 11, 0, 0, 0, local)
	updated := time.Date(2026, 1, 2, 11, 30, 0, 0, local)

	m := &DummyEntity{
		ProjectID: 1,
		Title:     "demo",
		StartDate: &start,
		CreatedAt: created,
		UpdatedAt: updated,
	}

	if err := m.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate returned error: %v", err)
	}
	if m.ID == uuid.Nil {
		t.Fatal("expected ID to be assigned")
	}
	if m.StartDate == nil {
		t.Fatal("expected StartDate to remain set")
	}
	if got := m.StartDate.Location(); got != time.UTC {
		t.Fatalf("expected StartDate in UTC, got %v", got)
	}
	if got := m.CreatedAt.Location(); got != time.UTC {
		t.Fatalf("expected CreatedAt in UTC, got %v", got)
	}
	if got := m.UpdatedAt.Location(); got != time.UTC {
		t.Fatalf("expected UpdatedAt in UTC, got %v", got)
	}
}

func TestDummyEntityBeforeCreatePreservesExistingID(t *testing.T) {
	existingID := uuid.New()
	m := &DummyEntity{ID: existingID}

	if err := m.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate returned error: %v", err)
	}
	if m.ID != existingID {
		t.Fatalf("expected ID %s to be preserved, got %s", existingID, m.ID)
	}
}
