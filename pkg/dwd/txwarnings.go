package dwd

import (
	"fmt"
	"sort"
	"time"
)

// PrepareTXWarnings converts an already fetched DWD snapshot
// to stable APRS object information fields.
//
// IMPORTANT:
//   - The packet timestamp is based on the warning start,
//     not on the polling time.
//   - Invalid or unavailable coordinates are rejected.
//   - No transmission takes place here.
func PrepareTXWarnings(
	feed *Feed,
	cfg Config,
	position GeoPosition,
	now time.Time,
	allocated ...map[string]GeoPosition,
) ([]TXWarning, error) {
	if feed == nil || feed.Warnings == nil {
		return nil, fmt.Errorf("invalid DWD feed")
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("DWD configuration: %w", err)
	}

	if !cfg.Enabled {
		return nil, nil
	}

	if position.RegionID != cfg.RegionID {
		return nil, fmt.Errorf("DWD position belongs to another region")
	}

	if position.Latitude < 47 || position.Latitude > 56 ||
		position.Longitude < 5 || position.Longitude > 16 {
		return nil, fmt.Errorf("invalid DWD coordinates")
	}

	warnings := make([]TXWarning, 0)
	seen := make(map[string]bool)

	for _, alert := range feed.RegionWarnings(cfg.RegionID) {
		if alert.Level < cfg.MinLevel {
			continue
		}

		start := alert.StartTime()
		end := alert.EndTime()

		if start.IsZero() || end.IsZero() {
			continue
		}

		if !end.After(now) || start.After(now) {
			continue
		}

		name := ObjectName(cfg.RegionID, alert)

		if seen[name] {
			return nil, fmt.Errorf(
				"duplicate APRS object name %s", name,
			)
		}

		seen[name] = true

		clustered := ClusterPosition(position, name)

		if len(allocated) > 0 {
			if p, ok := allocated[0][name]; ok {
				clustered = p
			}
		}

		// Stable timestamp prevents a new packet on every poll.
		packet := ObjectPacket(
			cfg.RegionID,
			alert,
			true,
			clustered.Latitude,
			clustered.Longitude,
			start,
		)

		warnings = append(warnings, TXWarning{
			ID:         name,
			ObjectName: name,
			Packet:     packet,
			Expires:    end,
		})
	}

	sort.Slice(warnings, func(i, j int) bool {
		return warnings[i].ID < warnings[j].ID
	})

	return warnings, nil
}
