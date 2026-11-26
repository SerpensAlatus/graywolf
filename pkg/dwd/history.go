package dwd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/chrissnell/graywolf/pkg/beacon"
)

type HistoryEntry struct {
	RegionID    string    `json:"region_id"`
	ObjectName  string    `json:"object_name"`
	Event       string    `json:"event"`
	Headline    string    `json:"headline"`
	Description string    `json:"description"`
	Level       int       `json:"level"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	ClearedAt   time.Time `json:"cleared_at"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	Packet      string    `json:"packet"`
}

type History map[string]HistoryEntry

func LoadHistory(path string) (History, error) {
	h := make(History)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return h, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &h); err != nil {
		return nil, err
	}
	if h == nil {
		h = make(History)
	}
	return h, nil
}

func SaveHistory(path string, h History) error {
	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}

	f, err := os.CreateTemp(filepath.Dir(path), ".dwd-history-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()

	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (e HistoryEntry) ClearPacket() string {
	return beacon.ObjectInfo(
		e.ObjectName,
		true,
		beacon.DHMZulu(e.ClearedAt.UTC()),
		e.Latitude,
		e.Longitude,
		0,
		'\\',
		'0',
		"",
		"DWD ALL CLEAR - "+aprsText(e.Event),
	)
}

func UpdateHistory(
	h History,
	feed *Feed,
	cfg Config,
	position GeoPosition,
	now time.Time,
	allocated ...map[string]GeoPosition,
) {
	for _, a := range feed.RegionWarnings(cfg.RegionID) {
		if a.Level < cfg.MinLevel ||
			a.StartTime().After(now) ||
			!a.EndTime().After(now) ||
			position.RegionID != cfg.RegionID {
			continue
		}

		name := ObjectName(cfg.RegionID, a)
		clustered := ClusterPosition(position, name)

		if len(allocated) > 0 {
			if p, ok := allocated[0][name]; ok {
				clustered = p
			}
		}

		h[name] = HistoryEntry{
			RegionID:    cfg.RegionID,
			ObjectName:  name,
			Event:       a.Event,
			Headline:    a.Headline,
			Description: a.Description,
			Level:       a.Level,
			Start:       a.StartTime().UTC(),
			End:         a.EndTime().UTC(),
			Latitude:    clustered.Latitude,
			Longitude:   clustered.Longitude,
			Packet: ObjectPacket(
				cfg.RegionID, a, true,
				clustered.Latitude,
				clustered.Longitude,
				a.StartTime(),
			),
		}
	}

	for id, entry := range h {
		present := false

		for _, a := range feed.RegionWarnings(entry.RegionID) {
			if ObjectName(entry.RegionID, a) == id &&
				!a.StartTime().After(now) &&
				a.EndTime().After(now) {
				present = true
				entry.End = a.EndTime().UTC()
				entry.ClearedAt = time.Time{}
				break
			}
		}

		if !present && entry.ClearedAt.IsZero() {
			entry.ClearedAt = now.UTC()
		}

		h[id] = entry
	}
}
