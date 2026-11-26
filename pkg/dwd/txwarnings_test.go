package dwd

import (
	"testing"
	"time"
)

func TestPrepareTXWarningsStablePackets(t *testing.T) {
	now := time.Date(
		2026, 11, 20, 18, 0, 0, 0, time.UTC,
	)

	cfg := DefaultConfig()

	alert := Alert{
		RegionName: "Kreis Unterallgäu",
		Event:      "WIND BÖEN",
		Level:      2,
		Start:      now.Add(-time.Hour).UnixMilli(),
		End:        now.Add(3 * time.Hour).UnixMilli(),
	}

	feed := &Feed{
		Warnings: map[string][]Alert{
			cfg.RegionID: {alert},
		},
	}

	position := GeoPosition{
		RegionID:  cfg.RegionID,
		Latitude:  48.050316,
		Longitude: 10.416557,
	}

	first, err := PrepareTXWarnings(
		feed, cfg, position, now,
	)
	if err != nil {
		t.Fatal(err)
	}

	second, err := PrepareTXWarnings(
		feed, cfg, position, now.Add(5*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(first) != 1 || len(second) != 1 {
		t.Fatal("warning was not prepared")
	}

	if first[0].Packet != second[0].Packet {
		t.Fatal("packet changes on every poll")
	}

	if first[0].ObjectName != second[0].ObjectName {
		t.Fatal("object name is unstable")
	}

	if err := validateTXWarning(first[0]); err != nil {
		t.Fatalf("invalid APRS object: %v", err)
	}
}

func TestPrepareTXWarningsLevelFilter(t *testing.T) {
	now := time.Now().UTC()
	cfg := DefaultConfig()
	cfg.MinLevel = 3

	feed := &Feed{
		Warnings: map[string][]Alert{
			cfg.RegionID: {
				{
					Event: "Wind",
					Level: 2,
					Start: now.Add(-time.Hour).UnixMilli(),
					End:   now.Add(time.Hour).UnixMilli(),
				},
			},
		},
	}

	position := GeoPosition{
		RegionID:  cfg.RegionID,
		Latitude:  48.050316,
		Longitude: 10.416557,
	}

	warnings, err := PrepareTXWarnings(
		feed, cfg, position, now,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(warnings) != 0 {
		t.Fatal("warning below minimum level was included")
	}
}

func TestAPRSGermanText(t *testing.T) {
	got := aprsText("Sturmböen über München")
	want := "STURMBOEEN UEBER MUENCHEN"

	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
