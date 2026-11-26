package dwdtx

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/chrissnell/graywolf/pkg/dwd"
)

func TestWorkerDryRunNeverTransmits(t *testing.T) {
	now := time.Date(
		2026, 11, 20, 18, 0, 0, 0, time.UTC,
	)

	cfg := dwd.DefaultConfig()
	cfg.TXMode = dwd.TXRF
	cfg.TXChannel = 5

	sink := &fakeSink{}

	worker := Worker{
		LoadConfig: func(context.Context) (dwd.Config, error) {
			return cfg, nil
		},
		Adapter: &Adapter{
			Sink:      sink,
			Source:    "DG2GSV-10",
			Channel:   5,
			RFEnabled: true,
		},
		StatePath: filepath.Join(t.TempDir(), "dwd-state.json"),
		RFArmed:   false,
		Now: func() time.Time {
			return now
		},
		Fetch: func(context.Context) (*dwd.Feed, error) {
			return &dwd.Feed{
				Warnings: map[string][]dwd.Alert{
					cfg.RegionID: {
						{
							Event: "Wind",
							Level: 2,
							Start: now.Add(-time.Hour).UnixMilli(),
							End:   now.Add(time.Hour).UnixMilli(),
						},
					},
				},
			}, nil
		},
		Geo: func(
			context.Context, string,
		) (dwd.GeoPosition, error) {
			return dwd.GeoPosition{
				RegionID:  cfg.RegionID,
				Latitude:  48.050316,
				Longitude: 10.416557,
			}, nil
		},
	}

	result, err := worker.Cycle(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if sink.Calls != 0 {
		t.Fatal("RF was used during dry run")
	}

	if result.DryRun != 1 || result.Queued != 0 {
		t.Fatalf("unexpected cycle result: %+v", result)
	}
}
