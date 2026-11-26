package dwd

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type ArchiveAlert struct {
	ID          string `gorm:"primaryKey" json:"id"`
	ObjectName  string `gorm:"index" json:"object_name"`
	RegionID    string `gorm:"index" json:"region_id"`
	RegionName  string `json:"region_name"`
	Event       string `gorm:"index" json:"event"`
	Headline    string `json:"headline"`
	Description string `json:"description"`
	Level       int    `gorm:"index" json:"level"`

	Start time.Time `gorm:"index" json:"start"`
	End   time.Time `json:"end"`

	FirstSeen time.Time  `json:"first_seen"`
	LastSeen  time.Time  `json:"last_seen"`
	UpdatedAt time.Time  `json:"updated_at"`
	ClearedAt *time.Time `json:"cleared_at"`

	Status  string `gorm:"index" json:"status"`
	RawJSON string `json:"raw_json"`
}

func (ArchiveAlert) TableName() string {
	return "dwd_alert_archive"
}

type ArchiveRevision struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	AlertID   string    `gorm:"index" json:"alert_id"`
	Timestamp time.Time `gorm:"index" json:"timestamp"`
	Status    string    `json:"status"`
	RawJSON   string    `json:"raw_json"`
}

func (ArchiveRevision) TableName() string {
	return "dwd_alert_revisions"
}

type ArchiveTX struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	Timestamp  time.Time `gorm:"index" json:"timestamp"`
	ObjectName string    `gorm:"index" json:"object_name"`
	Packet     string    `json:"packet"`
	Reason     string    `json:"reason"`
	Status     string    `gorm:"index" json:"status"`
	Kill       bool      `json:"kill"`
	Error      string    `json:"error"`
}

func (ArchiveTX) TableName() string {
	return "dwd_tx_log"
}

type Archive struct {
	DB *gorm.DB
}

func NewArchive(db *gorm.DB) (*Archive, error) {
	if db == nil {
		return nil, fmt.Errorf("DWD archive database missing")
	}

	err := db.AutoMigrate(
		&ArchiveAlert{},
		&ArchiveRevision{},
		&ArchiveTX{},
	)

	if err != nil {
		return nil, err
	}

	return &Archive{DB: db}, nil
}

func archiveID(regionID string, a Alert) string {
	hash := sha256.Sum256(
		[]byte(AlertKey(regionID, a)),
	)
	return fmt.Sprintf("%x", hash)
}

func archiveStatus(a Alert, now time.Time) string {
	if !a.EndTime().After(now) {
		return "expired"
	}

	if a.StartTime().After(now) {
		return "upcoming"
	}

	return "active"
}

func (a *Archive) RecordSnapshot(
	ctx context.Context,
	feed *Feed,
	regionID string,
	now time.Time,
) error {

	if feed == nil || feed.Warnings == nil {
		return fmt.Errorf("invalid DWD archive snapshot")
	}

	now = now.UTC()

	return a.DB.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			seen := make(map[string]bool)

			for _, alert := range feed.RegionWarnings(regionID) {

				if alert.Level < 1 || alert.Level > 4 {
					continue
				}

				if alert.Start <= 0 || alert.End <= alert.Start {
					continue
				}

				id := archiveID(regionID, alert)

				if seen[id] {
					continue
				}

				seen[id] = true

				raw, err := json.Marshal(alert)
				if err != nil {
					return err
				}

				var row ArchiveAlert

				query := tx.Where("id = ?", id).Find(&row)
				if query.Error != nil {
					return query.Error
				}

				isNew := query.RowsAffected == 0
				status := archiveStatus(alert, now)

				changed := isNew ||
					row.RawJSON != string(raw) ||
					row.Status != status

				if isNew {
					row.FirstSeen = now
				}

				row.ID = id
				row.ObjectName = ObjectName(regionID, alert)
				row.RegionID = regionID
				row.RegionName = alert.RegionName
				row.Event = alert.Event
				row.Headline = alert.Headline
				row.Description = alert.Description
				row.Level = alert.Level
				row.Start = alert.StartTime().UTC()
				row.End = alert.EndTime().UTC()
				row.LastSeen = now
				row.Status = status
				row.RawJSON = string(raw)

				if status == "expired" {
					if row.ClearedAt == nil {
						t := now
						row.ClearedAt = &t
					}
				} else {
					row.ClearedAt = nil
				}

				if changed {
					row.UpdatedAt = now

					if err := tx.Save(&row).Error; err != nil {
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
				} else {
					if err := tx.Model(&row).
						UpdateColumn("last_seen", now).
						Error; err != nil {
						return err
					}
				}
			}

			// Only a successful snapshot may close warnings.
			var previous []ArchiveAlert

			err := tx.Where(
				"region_id = ? AND status IN ?",
				regionID,
				[]string{"active", "upcoming"},
			).Find(&previous).Error

			if err != nil {
				return err
			}

			for _, row := range previous {
				if seen[row.ID] {
					continue
				}

				row.Status = "withdrawn"

				if !row.End.After(now) {
					row.Status = "expired"
				}

				row.UpdatedAt = now
				t := now
				row.ClearedAt = &t

				if err := tx.Save(&row).Error; err != nil {
					return err
				}

				revision := ArchiveRevision{
					AlertID:   row.ID,
					Timestamp: now,
					Status:    row.Status,
					RawJSON:   row.RawJSON,
				}

				if err := tx.Create(&revision).Error; err != nil {
					return err
				}
			}

			return nil
		},
	)
}

func (a *Archive) RecordTX(
	ctx context.Context,
	action TXAction,
	status string,
	txErr error,
	now time.Time,
) error {

	entry := ArchiveTX{
		Timestamp:  now.UTC(),
		ObjectName: action.ObjectName,
		Packet:     action.Packet,
		Reason:     action.Reason,
		Status:     status,
		Kill:       action.Kill,
	}

	if txErr != nil {
		entry.Error = txErr.Error()
	}

	return a.DB.WithContext(ctx).Create(&entry).Error
}
