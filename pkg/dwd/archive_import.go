package dwd

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

func (a *Archive) ImportLegacyHistory(
	ctx context.Context,
	path string,
	now time.Time,
) (int, error) {

	history, err := LoadHistory(path)
	if err != nil {
		return 0, err
	}

	imported := 0
	now = now.UTC()

	err = a.DB.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			for _, entry := range history {

				if entry.RegionID == "" ||
					entry.Event == "" ||
					entry.Start.IsZero() ||
					!entry.End.After(entry.Start) {
					continue
				}

				alert := Alert{
					Event:       entry.Event,
					Headline:    entry.Headline,
					Description: entry.Description,
					Level:       entry.Level,
					Start:       entry.Start.UnixMilli(),
					End:         entry.End.UnixMilli(),
				}

				id := archiveID(entry.RegionID, alert)

				var existing int64

				if err := tx.Model(&ArchiveAlert{}).
					Where("id = ?", id).
					Count(&existing).Error; err != nil {
					return err
				}

				if existing > 0 {
					continue
				}

				raw, err := json.Marshal(alert)
				if err != nil {
					return err
				}

				status := archiveStatus(alert, now)

				var cleared *time.Time

				if !entry.ClearedAt.IsZero() {
					t := entry.ClearedAt.UTC()
					cleared = &t

					if t.Before(entry.End) {
						status = "withdrawn"
					} else {
						status = "expired"
					}
				}

				row := ArchiveAlert{
					ID:          id,
					ObjectName:  entry.ObjectName,
					RegionID:    entry.RegionID,
					Event:       entry.Event,
					Headline:    entry.Headline,
					Description: entry.Description,
					Level:       entry.Level,
					Start:       entry.Start.UTC(),
					End:         entry.End.UTC(),
					UpdatedAt:   now,
					ClearedAt:   cleared,
					Status:      status,
					RawJSON:     string(raw),
				}

				if err := tx.Create(&row).Error; err != nil {
					return err
				}

				revision := ArchiveRevision{
					AlertID:   id,
					Timestamp: now,
					Status:    status,
					RawJSON:   string(raw),
				}

				if err := tx.Create(&revision).Error; err != nil {
					return err
				}

				imported++
			}

			return nil
		},
	)

	if err != nil {
		return 0, err
	}

	return imported, nil
}
