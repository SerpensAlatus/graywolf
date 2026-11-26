package dwd

import (
	"fmt"
	"strings"
	"time"
)

// Config defines the settings for DWD Weather Alerts.
// TX is disabled by default.
type Config struct {
	ClearRetentionHours int    `json:"clear_retention_hours"`
	TXRepeatMin         int    `json:"tx_repeat_min"`
	TXMaxPerCycle       int    `json:"tx_max_per_cycle"`
	TXPath              string `json:"tx_path"`
	Enabled             bool   `json:"enabled"`
	RegionID            string `json:"region_id"`
	MinLevel            int    `json:"min_level"`
	IntervalMin         int    `json:"interval_min"`
	ShowDashboard       bool   `json:"show_dashboard"`
	ShowMap             bool   `json:"show_map"`
	TXMode              string `json:"tx_mode"`
	TXChannel           uint32 `json:"tx_channel"`
	KillObjects         bool   `json:"kill_objects"`
}

const (
	TXOff  = "off"
	TXRF   = "rf"
	TXIS   = "is"
	TXBoth = "both"
)

// DefaultConfig returns safe settings.
// No RF or APRS-IS transmission is enabled.
func DefaultConfig() Config {
	return Config{
		ClearRetentionHours: 24,
		TXRepeatMin:         30,
		TXMaxPerCycle:       2,
		Enabled:             true,
		RegionID:            UnterallgaeuID,
		MinLevel:            2,
		IntervalMin:         5,
		ShowDashboard:       true,
		ShowMap:             true,
		TXMode:              TXOff,
		TXChannel:           0,
		KillObjects:         true,
	}
}

// Validate checks whether settings are acceptable.
func (c Config) Validate() error {
	if c.ClearRetentionHours < 0 || c.ClearRetentionHours > 72 {
		return fmt.Errorf("clear retention must be 0-72 hours")
	}

	if c.TXRepeatMin != 0 && (c.TXRepeatMin < 30 || c.TXRepeatMin > 180) {
		return fmt.Errorf("TX repeat interval must be 30-180 minutes")
	}
	if c.TXMaxPerCycle < 0 || c.TXMaxPerCycle > 2 {
		return fmt.Errorf("TX maximum must be 1 or 2")
	}
	if strings.TrimSpace(c.TXPath) != "" {
		parts := strings.Split(c.TXPath, ",")
		if len(parts) > 2 {
			return fmt.Errorf("maximum two digipeater addresses")
		}
		for _, part := range parts {
			part = strings.TrimSpace(part)
			switch part {
			case "WIDE1-1", "WIDE2-1", "WIDE2-2":
			default:
				return fmt.Errorf("invalid DWD digipeater path: %s", part)
			}
		}
	}

	if !ValidCountyID(c.RegionID) {
		return fmt.Errorf("DWD region ID is required")
	}

	if c.MinLevel < 1 || c.MinLevel > 4 {
		return fmt.Errorf("minimum warning level must be 1-4")
	}

	if c.IntervalMin < 5 || c.IntervalMin > 60 {
		return fmt.Errorf("poll interval must be 5-60 minutes")
	}

	switch c.TXMode {
	case TXOff, TXRF, TXIS, TXBoth:
	default:
		return fmt.Errorf("invalid TX mode: %q", c.TXMode)
	}

	if (c.TXMode == TXRF || c.TXMode == TXBoth) &&
		c.TXChannel == 0 {
		return fmt.Errorf("RF transmission requires a channel")
	}

	return nil
}

func (c Config) PollInterval() time.Duration {
	return time.Duration(c.IntervalMin) * time.Minute
}

func (c Config) ClearRetention() time.Duration {
	return time.Duration(c.ClearRetentionHours) * time.Hour
}
