package dwd

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestArchiveLifecycle(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "dwd-test.db")

	db, err := gorm.Open(
		sqlite.Open(path), &gorm.Config{},
	)
	if err != nil {
		t.Fatal(err)
	}

	archive, err := NewArchive(db)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC().Truncate(time.Second)

	alert := Alert{
		RegionName:  "Unterallgaeu",
		Event:       "FROST",
		Headline:    "Amtliche Warnung vor Frost",
		Description: "Temperaturen bis -5 Grad",
		Level:       1,
		Start:       now.Add(-time.Hour).UnixMilli(),
		End:         now.Add(time.Hour).UnixMilli(),
	}

	feed := &Feed{
		Warnings: map[string][]Alert{
			UnterallgaeuID: {alert},
		},
	}

	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	count := func(model any, expected int64) {
		t.Helper()

		var n int64
		check(db.Model(model).Count(&n).Error)

		if n != expected {
			t.Fatalf(
				"expected %d records, got %d",
				expected, n,
			)
		}
	}

	check(archive.RecordSnapshot(
		ctx, feed, UnterallgaeuID, now,
	))

	count(&ArchiveAlert{}, 1)
	count(&ArchiveRevision{}, 1)

	t.Log("New level 1 warning archived")

	// Repeated snapshot must not create duplicates.
	check(archive.RecordSnapshot(
		ctx, feed, UnterallgaeuID,
		now.Add(5*time.Minute),
	))

	count(&ArchiveAlert{}, 1)
	count(&ArchiveRevision{}, 1)

	t.Log("Duplicate snapshot correctly ignored")

	// Modify warning description.
	alert.Description = "Temperaturen bis -8 Grad"
	feed.Warnings[UnterallgaeuID] = []Alert{alert}

	check(archive.RecordSnapshot(
		ctx, feed, UnterallgaeuID,
		now.Add(10*time.Minute),
	))

	count(&ArchiveAlert{}, 1)
	count(&ArchiveRevision{}, 2)

	t.Log("Warning revision archived")

	// Invalid snapshots must never close warnings.
	if archive.RecordSnapshot(
		ctx, nil, UnterallgaeuID, now,
	) == nil {
		t.Fatal("invalid snapshot accepted")
	}

	count(&ArchiveRevision{}, 2)

	t.Log("Invalid snapshot correctly rejected")

	// Warning expires.
	feed.Warnings[UnterallgaeuID] = []Alert{}

	check(archive.RecordSnapshot(
		ctx, feed, UnterallgaeuID,
		now.Add(2*time.Hour),
	))

	count(&ArchiveAlert{}, 1)
	count(&ArchiveRevision{}, 3)

	var row ArchiveAlert
	check(db.First(&row).Error)

	if row.Status != "expired" {
		t.Fatalf("unexpected status: %s", row.Status)
	}

	if row.ClearedAt == nil {
		t.Fatal("missing cleared timestamp")
	}

	t.Log("Expired warning retained permanently")

	// Record APRS transmission.
	check(archive.RecordTX(
		ctx,
		TXAction{
			ObjectName: ObjectName(UnterallgaeuID, alert),
			Packet:     "TEST PACKET",
			Reason:     "archive test",
		},
		"dispatched",
		nil,
		now,
	))

	count(&ArchiveTX{}, 1)

	t.Log("APRS transmission logged")

	// Close database and reopen.
	sqlDB, err := db.DB()
	check(err)
	check(sqlDB.Close())

	db, err = gorm.Open(
		sqlite.Open(path), &gorm.Config{},
	)
	check(err)

	_, err = NewArchive(db)
	check(err)

	count(&ArchiveAlert{}, 1)
	count(&ArchiveRevision{}, 3)
	count(&ArchiveTX{}, 1)

	sqlDB, err = db.DB()
	check(err)
	check(sqlDB.Close())

	t.Log("Archive survived database restart")
}
