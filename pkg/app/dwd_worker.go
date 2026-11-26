package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"time"

	"github.com/chrissnell/graywolf/pkg/dwd"
	"github.com/chrissnell/graywolf/pkg/dwdtx"
	"gorm.io/gorm"
)

// loadDWDSettings reads the configuration saved by
// /api/dwd/config in Graywolf's existing SQLite database.
func (a *App) loadDWDSettings(ctx context.Context) (dwd.Config, error) {
	cfg := dwd.DefaultConfig()
	db := a.store.DB()

	if !db.Migrator().HasTable("dwd_settings") {
		return cfg, nil
	}

	var row struct {
		Payload string
	}

	err := db.WithContext(ctx).
		Table("dwd_settings").
		Select("payload").
		Where("id = ?", 1).
		Take(&row).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}

	if err := json.Unmarshal([]byte(row.Payload), &cfg); err != nil {
		return dwd.Config{}, err
	}

	if err := cfg.Validate(); err != nil {
		return dwd.Config{}, err
	}

	return cfg, nil
}

func (a *App) runDWDWorker(ctx context.Context) {
	armed := os.Getenv("GRAYWOLF_DWD_RF_ARMED") == "1"
	source := os.Getenv("GRAYWOLF_DWD_SOURCE")
	if source == "" {
		armed = false
	}
	adapter := &dwdtx.Adapter{
		Sink:            a.gov,
		ConfirmDispatch: true,
		Source:          source,
		RFEnabled:       armed,
	}

	archive, archiveErr := dwd.NewArchive(a.store.DB())

	if archiveErr != nil {
		a.logger.Error(
			"DWD archive initialization failed",
			"err", archiveErr,
		)
	} else {
		a.logger.Info("DWD SQLite archive initialized")

		imported, importErr := archive.ImportLegacyHistory(
			ctx,
			dwdtx.DefaultStatePath()+".history.json",
			time.Now().UTC(),
		)

		if importErr != nil {
			a.logger.Error(
				"DWD legacy history import failed",
				"err", importErr,
			)
		} else {
			a.logger.Info(
				"DWD legacy history imported",
				"warnings", imported,
			)
		}

	}

	worker := &dwdtx.Worker{
		Archive:    archive,
		LoadConfig: a.loadDWDSettings,
		Adapter:    adapter,
		StatePath:  dwdtx.DefaultStatePath(),
		Logger:     a.logger.With("component", "dwd"),
		RFArmed:    armed,
	}

	a.logger.Info(
		"DWD weather alert worker starting",
		"rf_armed", armed,
	)

	err := worker.Run(ctx)

	if err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("DWD worker stopped", "err", err)
	}
}

func dwdTestCoordinate(v float64, longitude bool) string {
	direction := "N"
	width := 2
	if longitude {
		direction = "E"
		width = 3
	}
	if v < 0 {
		if longitude {
			direction = "W"
		} else {
			direction = "S"
		}
	}

	v = math.Abs(v)
	total := int(math.Round(v * 6000))
	degrees := total / 6000
	minutes := total % 6000

	return fmt.Sprintf("%0*d%02d.%02d%s",
		width, degrees, minutes/100, minutes%100, direction)
}

func (a *App) sendDWDTest(ctx context.Context, kill bool) error {
	cfg, err := a.loadDWDSettings(ctx)
	if err != nil {
		return err
	}

	if !cfg.Enabled {
		return fmt.Errorf("DWD is disabled")
	}

	if cfg.TXMode != dwd.TXRF && cfg.TXMode != dwd.TXBoth {
		return fmt.Errorf("RF transmission is disabled")
	}

	source := os.Getenv("GRAYWOLF_DWD_SOURCE")

	if os.Getenv("GRAYWOLF_DWD_RF_ARMED") != "1" || source == "" {
		return fmt.Errorf("DWD RF is not armed")
	}

	// Fixed test position in Unterallgaeu.
	// Never use a real weather warning symbol or message.
	position, err := dwd.LookupCountyPosition(ctx, cfg.RegionID)
	if err != nil {
		return fmt.Errorf("DWD test geometry: %w", err)
	}

	latitude := dwdTestCoordinate(position.Latitude, false)
	longitude := dwdTestCoordinate(position.Longitude, true)

	objectName := "T" + cfg.RegionID[1:]

	now := time.Now().UTC()
	marker := "*"
	if kill {
		marker = "_"
	}

	packet := fmt.Sprintf(
		";%s%s%sz%s/%s-DWD MODULE TEST - NO WEATHER WARNING",
		objectName,
		marker,
		now.Format("021504"),
		latitude,
		longitude,
	)

	adapter := &dwdtx.Adapter{
		Sink:            a.gov,
		Source:          source,
		Channel:         cfg.TXChannel,
		Path:            cfg.TXPath,
		RFEnabled:       true,
		ConfirmDispatch: true,
	}

	result, err := adapter.SubmitAction(ctx, dwd.TXAction{
		ID:         objectName,
		ObjectName: objectName,
		Packet:     packet,
		Kill:       kill,
		Reason:     "manual module test",
	})

	if err != nil {
		return err
	}

	if result.Status != "dispatched" {
		return fmt.Errorf("test TX status: %s", result.Status)
	}

	a.logger.Info("DWD manual test completed",
		"object", objectName,
		"kill", kill,
		"status", result.Status,
	)

	return nil
}
