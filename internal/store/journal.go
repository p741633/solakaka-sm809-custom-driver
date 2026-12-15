package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"solakaka-sm809/internal/holtek"
)

const JournalSchemaVersion = 1

// WriteRecord is this application's own record of a completed transfer. It is
// not a device read-back and must never be presented as verified device state.
type WriteRecord struct {
	DeviceID    string `json:"deviceId"`
	ProfileID   string `json:"profileId"`
	ProfileName string `json:"profileName"`
	// Layer is a legacy protocol-block field from the former layered
	// profile format. The app no longer selects layers and always writes the
	// active block. It is omitted for new records and ignored on lookup.
	Layer      int          `json:"layer,omitempty"`
	Table      holtek.Table `json:"table"`
	Digest     string       `json:"digest"`
	RecordedAt time.Time    `json:"recordedAt"`
	Outcome    string       `json:"outcome"`
}

// OutcomeTransferComplete is the only success outcome this app records. The
// device cannot be read back, so no other success claim is possible.
const OutcomeTransferComplete = "transfer-complete-unverified"

type journalData struct {
	SchemaVersion int           `json:"schemaVersion"`
	Records       []WriteRecord `json:"records"`
}

// Journal is a concurrency-safe app-side last-written record.
type Journal struct {
	mu   sync.RWMutex
	path string
	data journalData
}

// OpenJournal loads or creates the last-written journal.
func OpenJournal(path string) (*Journal, error) {
	if path == "" {
		return nil, errors.New("store: journal path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	j := &Journal{path: path, data: journalData{SchemaVersion: JournalSchemaVersion}}
	raw, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(raw, &j.data); err != nil {
			return nil, fmt.Errorf("store: journal is not valid JSON: %w", err)
		}
		if j.data.SchemaVersion != JournalSchemaVersion {
			return nil, fmt.Errorf("store: unsupported journal schema version %d", j.data.SchemaVersion)
		}
	case os.IsNotExist(err):
		// The file is created on the first successful transfer.
	default:
		return nil, err
	}
	return j, nil
}

// Record stores the last transfer for one device. The active button block is
// the only one this application writes.
func (j *Journal) Record(rec WriteRecord) error {
	if rec.DeviceID == "" || rec.ProfileID == "" {
		return errors.New("store: incomplete write record")
	}
	if rec.Layer != 0 && rec.Layer != 1 {
		return errors.New("store: unsupported legacy write-record layer")
	}
	if rec.Digest == "" {
		rec.Digest = rec.Table.Digest()
	}
	if rec.Outcome == "" {
		rec.Outcome = OutcomeTransferComplete
	}
	rec.RecordedAt = time.Now().UTC()
	j.mu.Lock()
	defer j.mu.Unlock()
	replaced := false
	for i := range j.data.Records {
		r := &j.data.Records[i]
		if r.DeviceID == rec.DeviceID {
			*r = rec
			replaced = true
			break
		}
	}
	if !replaced {
		j.data.Records = append(j.data.Records, rec)
	}
	return j.saveLocked()
}

// Lookup returns the last app-recorded transfer for a device. The optional
// legacy layer argument is accepted for older callers and ignored: the
// active button block is the only table the application writes.
func (j *Journal) Lookup(deviceID string, _ ...int) (WriteRecord, bool) {
	j.mu.RLock()
	defer j.mu.RUnlock()
	for _, r := range j.data.Records {
		if r.DeviceID == deviceID {
			return r, true
		}
	}
	return WriteRecord{}, false
}

// Records returns all records, newest first. The tables are copied.
func (j *Journal) Records() []WriteRecord {
	j.mu.RLock()
	defer j.mu.RUnlock()
	out := make([]WriteRecord, len(j.data.Records))
	copy(out, j.data.Records)
	return out
}

// Backup copies the current journal state into the backup directory before a
// device write. It does not replace the journal itself.
func (j *Journal) Backup(dir, reason string) (string, error) {
	j.mu.RLock()
	raw, err := json.MarshalIndent(j.data, "", "  ")
	j.mu.RUnlock()
	if err != nil {
		return "", err
	}
	raw = append(raw, '\n')
	name := fmt.Sprintf("last-written-%s-%s.json", time.Now().UTC().Format("20060102-150405.000000000"), sanitizeReason(reason))
	if err := writeFileAtomic(filepath.Join(dir, name), raw, 0o600); err != nil {
		return "", err
	}
	return name, nil
}

func (j *Journal) saveLocked() error {
	raw, err := json.MarshalIndent(j.data, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return writeFileAtomic(j.path, raw, 0o600)
}
