package store

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/geowncl-prog/orleon-receptionist/internal/receptionist"
)

// JSONLStore appends validated leads to a local JSON Lines file (0600 perms)
// and supports atomic deletion by ID and retention-based pruning.
type JSONLStore struct {
	mu   sync.Mutex
	path string
}

// NewJSONLStore prepares a local JSONL lead store at path.
func NewJSONLStore(path string) (*JSONLStore, error) {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
	}
	return &JSONLStore{path: path}, nil
}

func (s *JSONLStore) CreateLead(_ context.Context, in receptionist.LeadInput) (receptionist.Lead, error) {
	lead := receptionist.Lead{
		ID:         newID(),
		Slug:       in.Slug,
		Name:       in.Name,
		Phone:      in.Phone,
		Email:      in.Email,
		Interest:   in.Interest,
		Note:       in.Note,
		AfterHours: in.AfterHours,
		CreatedAt:  time.Now().UTC(),
	}
	line, err := json.Marshal(lead)
	if err != nil {
		return receptionist.Lead{}, err
	}
	line = append(line, '\n')

	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return receptionist.Lead{}, err
	}
	defer f.Close()
	if _, err := f.Write(line); err != nil {
		return receptionist.Lead{}, err
	}
	return lead, nil
}

// DeleteByID atomically removes a single lead matching id (data-subject deletion).
// Returns true if a matching lead was found and removed.
func (s *JSONLStore) DeleteByID(id string) (bool, error) {
	target := strings.TrimSpace(id)
	if target == "" {
		return false, errors.New("lead id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	removed, err := s.filterLocked(func(lead receptionist.Lead) bool {
		return lead.ID != target
	})
	return removed > 0, err
}

// PruneOlderThan atomically removes all leads whose CreatedAt is strictly before cutoff.
// Returns the number of leads removed.
func (s *JSONLStore) PruneOlderThan(cutoff time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.filterLocked(func(lead receptionist.Lead) bool {
		return !lead.CreatedAt.Before(cutoff)
	})
}

func (s *JSONLStore) filterLocked(keep func(receptionist.Lead) bool) (int, error) {
	f, err := os.Open(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}

	var kept [][]byte
	removed := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		raw := strings.TrimSpace(sc.Text())
		if raw == "" {
			continue
		}
		var lead receptionist.Lead
		if err := json.Unmarshal([]byte(raw), &lead); err != nil {
			// Preserve unparseable lines untouched to avoid silent data corruption.
			kept = append(kept, []byte(raw))
			continue
		}
		if keep(lead) {
			kept = append(kept, []byte(raw))
		} else {
			removed++
		}
	}
	scanErr := sc.Err()
	_ = f.Close()
	if scanErr != nil {
		return 0, scanErr
	}
	if removed == 0 {
		return 0, nil
	}

	tmpPath := s.path + ".tmp"
	out, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	for _, line := range kept {
		if _, err := out.Write(append(line, '\n')); err != nil {
			_ = out.Close()
			_ = os.Remove(tmpPath)
			return 0, err
		}
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return 0, err
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		_ = os.Remove(tmpPath)
		return 0, err
	}
	return removed, nil
}

func newID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("lead-%d", time.Now().UnixNano())
	}
	return "lead-" + hex.EncodeToString(b[:])
}
