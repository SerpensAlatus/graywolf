package dwd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// TXWarning represents a fully prepared APRS warning object.
// Packet must contain the information field of an APRS object,
// beginning with ';'. The AX.25 frame is built by Graywolf.
type TXWarning struct {
	ID         string    `json:"id"`
	ObjectName string    `json:"object_name"`
	Packet     string    `json:"packet"`
	Expires    time.Time `json:"expires"`
}

// TXRecord stores the last successfully submitted warning.
type TXRecord struct {
	ObjectName string    `json:"object_name"`
	Packet     string    `json:"packet"`
	LastSent   time.Time `json:"last_sent"`
}

// TXState survives Graywolf restarts.
type TXState struct {
	Active map[string]TXRecord `json:"active"`
}

// TXAction is a proposed transmission, not a completed one.
type TXAction struct {
	ID         string
	ObjectName string
	Packet     string
	Kill       bool
	Reason     string
}

// TXPlanner controls retries and minimum intervals.
type TXPlanner struct {
	DisableKills   bool
	RepeatInterval time.Duration
	MaxPerCycle    int
}

func DefaultTXPlanner() TXPlanner {
	return TXPlanner{
		RepeatInterval: 30 * time.Minute,
		MaxPerCycle:    2,
	}
}

func validateTXWarning(w TXWarning) error {
	if w.ID == "" {
		return fmt.Errorf("missing warning ID")
	}
	if len(w.ObjectName) != 9 {
		return fmt.Errorf("APRS object name must have 9 characters")
	}
	if len(w.Packet) < 12 || w.Packet[0] != ';' {
		return fmt.Errorf("invalid APRS object information field")
	}
	if w.Packet[1:10] != w.ObjectName {
		return fmt.Errorf("object name does not match APRS payload")
	}
	if w.Packet[10] != '*' {
		return fmt.Errorf("active APRS object must have '*' flag")
	}
	if w.Expires.IsZero() {
		return fmt.Errorf("missing warning expiration")
	}
	return nil
}

// Plan returns proposed APRS transmissions.
//
// snapshotValid must be true only after a complete,
// successful DWD warning fetch.
// An unsuccessful fetch must never cause kill objects.
//
// No state is changed by Plan. The caller must commit a
// successful TX submission using Commit.
func (p TXPlanner) Plan(
	now time.Time,
	warnings []TXWarning,
	state TXState,
	snapshotValid bool,
) ([]TXAction, error) {
	if !snapshotValid {
		return nil, nil
	}

	if p.RepeatInterval < 30*time.Minute {
		return nil, fmt.Errorf("repeat interval below 30 minutes")
	}

	if p.MaxPerCycle < 1 || p.MaxPerCycle > 2 {
		return nil, fmt.Errorf("max transmissions per cycle must be 1 or 2")
	}

	current := make(map[string]TXWarning)

	for _, w := range warnings {
		if err := validateTXWarning(w); err != nil {
			return nil, fmt.Errorf("%s: %w", w.ID, err)
		}
		if _, exists := current[w.ID]; exists {
			return nil, fmt.Errorf("duplicate warning ID %s", w.ID)
		}
		if now.Before(w.Expires) {
			current[w.ID] = w
		}
	}

	var actions []TXAction

	// Retract warnings no longer present in a valid snapshot.
	for id, old := range state.Active {
		if p.DisableKills {
			continue
		}
		_, exists := current[id]
		if exists {
			continue
		}

		if len(old.Packet) < 12 ||
			old.Packet[0] != ';' ||
			old.Packet[10] != '*' {
			return nil, fmt.Errorf("invalid saved packet for %s", id)
		}

		kill := []byte(old.Packet)
		kill[10] = '_'

		actions = append(actions, TXAction{
			ID:         id,
			ObjectName: old.ObjectName,
			Packet:     string(kill),
			Kill:       true,
			Reason:     "warning ended",
		})
	}

	for id, w := range current {
		old, exists := state.Active[id]

		reason := "new warning"

		switch {
		case !exists:
			// New warning.
		case old.Packet != w.Packet:
			reason = "warning changed"
		case now.Sub(old.LastSent) < p.RepeatInterval:
			continue
		default:
			reason = "scheduled repeat"
		}

		actions = append(actions, TXAction{
			ID:         id,
			ObjectName: w.ObjectName,
			Packet:     w.Packet,
			Reason:     reason,
		})
	}

	// Deterministic ordering: withdrawals first, then IDs.
	sort.Slice(actions, func(i, j int) bool {
		if actions[i].Kill != actions[j].Kill {
			return actions[i].Kill
		}
		return actions[i].ID < actions[j].ID
	})

	if len(actions) > p.MaxPerCycle {
		actions = actions[:p.MaxPerCycle]
	}

	return actions, nil
}

// Commit records a transmission accepted by the TX subsystem.
// Never call Commit for a dry-run or a rejected submission.
func (s *TXState) Commit(action TXAction, now time.Time) {
	if s.Active == nil {
		s.Active = make(map[string]TXRecord)
	}

	if action.Kill {
		delete(s.Active, action.ID)
		return
	}

	s.Active[action.ID] = TXRecord{
		ObjectName: action.ObjectName,
		Packet:     action.Packet,
		LastSent:   now,
	}
}

// SaveTXState writes state atomically to disk.
func SaveTXState(path string, state TXState) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	file, err := os.CreateTemp(dir, ".dwd-tx-*")
	if err != nil {
		return err
	}

	name := file.Name()
	defer os.Remove(name)

	if err := file.Chmod(0600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(name, path)
}

func LoadTXState(path string) (TXState, error) {
	var state TXState

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return TXState{Active: make(map[string]TXRecord)}, nil
	}
	if err != nil {
		return state, err
	}

	if err := json.Unmarshal(data, &state); err != nil {
		return state, err
	}

	if state.Active == nil {
		state.Active = make(map[string]TXRecord)
	}

	return state, nil
}
