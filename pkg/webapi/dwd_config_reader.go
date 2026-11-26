package webapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/chrissnell/graywolf/pkg/dwd"
	"gorm.io/gorm"
)

// loadDWDConfig loads the persisted DWD configuration.
//
// If no configuration has been saved yet, safe defaults are
// returned. Database failures and invalid stored settings
// are reported rather than silently ignored.
func (s *Server) loadDWDConfig(ctx context.Context) (dwd.Config, error) {
	cfg := dwd.DefaultConfig()

	db, err := s.dwdDatabase()
	if err != nil {
		return cfg, fmt.Errorf("open DWD settings: %w", err)
	}

	var row dwdSettingsRow

	err = db.WithContext(ctx).First(&row, 1).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return cfg, nil
	}

	if err != nil {
		return cfg, fmt.Errorf("read DWD settings: %w", err)
	}

	if err := json.Unmarshal([]byte(row.Payload), &cfg); err != nil {
		return dwd.Config{}, fmt.Errorf(
			"decode DWD settings: %w", err,
		)
	}

	if err := cfg.Validate(); err != nil {
		return dwd.Config{}, fmt.Errorf(
			"invalid stored DWD settings: %w", err,
		)
	}

	return cfg, nil
}
