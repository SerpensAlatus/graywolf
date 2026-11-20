package dwd

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

type Changes struct {
	New     []string
	Updated []string
	Missing []string
}

type State struct {
	Versions map[string]string `json:"versions"`
}

func AlertKey(regionID string, a Alert) string {
	return regionID + ":" + a.Event + ":" +
		strconv.FormatInt(a.Start, 10)
}

func AlertVersion(a Alert) string {
	data, _ := json.Marshal(a)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func LoadState(path string) (*State, error) {
	s := &State{Versions: make(map[string]string)}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(data, s); err != nil {
		return nil, err
	}
	if s.Versions == nil {
		s.Versions = make(map[string]string)
	}

	return s, nil
}

func (s *State) Compare(
	regionID string, alerts []Alert,
) Changes {
	var changes Changes
	current := make(map[string]string)

	for _, a := range alerts {
		key := AlertKey(regionID, a)
		version := AlertVersion(a)
		current[key] = version

		old, exists := s.Versions[key]
		switch {
		case !exists:
			changes.New = append(changes.New, key)
		case old != version:
			changes.Updated = append(changes.Updated, key)
		}
	}

	for key := range s.Versions {
		if _, exists := current[key]; !exists {
			changes.Missing = append(changes.Missing, key)
		}
	}

	s.Versions = current
	return changes
}

func (s *State) Save(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".dwd-state-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())

	if err := f.Chmod(0600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return fmt.Errorf("save DWD state: %w", err)
	}
	return nil
}
