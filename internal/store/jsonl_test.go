package store

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/geowncl-prog/orleon-receptionist/internal/receptionist"
)

func TestJSONLStore_DeleteByIDAndPruneOlderThan(t *testing.T) {
	p := filepath.Join(t.TempDir(), "synthetic_leads.jsonl")
	st, err := NewJSONLStore(p)
	if err != nil {
		t.Fatalf("NewJSONLStore: %v", err)
	}

	// Write 3 synthetic leads: 1 old (120 days ago), 2 recent.
	oldLead := receptionist.Lead{
		ID:        "lead-old-synthetic",
		Slug:      "auto-dealer",
		Name:      "Old Synthetic",
		Phone:     "+1-555-0100",
		CreatedAt: time.Now().UTC().AddDate(0, 0, -120),
	}
	rawOld, _ := json.Marshal(oldLead)
	if err := os.WriteFile(p, append(rawOld, '\n'), 0o600); err != nil {
		t.Fatalf("seed old lead: %v", err)
	}

	l1, err := st.CreateLead(context.Background(), receptionist.LeadInput{
		Slug: "auto-dealer", Name: "Synthetic One", Phone: "+1-555-0101", Consent: true,
	})
	if err != nil {
		t.Fatalf("CreateLead l1: %v", err)
	}
	l2, err := st.CreateLead(context.Background(), receptionist.LeadInput{
		Slug: "auto-dealer", Name: "Synthetic Two", Email: "two@example.com", Consent: true,
	})
	if err != nil {
		t.Fatalf("CreateLead l2: %v", err)
	}

	// 1. Prune leads older than 90 days -> removes only oldLead.
	pruned, err := st.PruneOlderThan(time.Now().UTC().AddDate(0, 0, -90))
	if err != nil {
		t.Fatalf("PruneOlderThan: %v", err)
	}
	if pruned != 1 {
		t.Fatalf("expected 1 pruned lead, got %d", pruned)
	}

	// 2. Delete l1 by ID -> removes only l1, preserves l2.
	deleted, err := st.DeleteByID(l1.ID)
	if err != nil {
		t.Fatalf("DeleteByID: %v", err)
	}
	if !deleted {
		t.Fatalf("expected DeleteByID(%s) to return true", l1.ID)
	}

	// Deleting nonexistent ID returns false, nil.
	deletedAgain, err := st.DeleteByID("lead-does-not-exist")
	if err != nil || deletedAgain {
		t.Fatalf("expected (false, nil) for missing id, got (%v, %v)", deletedAgain, err)
	}

	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], l2.ID) {
		t.Fatalf("expected only %s remaining, got: %s", l2.ID, string(raw))
	}
}
