package webapi

import (
	"encoding/json"
	"errors"
	"gorm.io/gorm"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/chrissnell/graywolf/pkg/dwd"
)

type dwdWarningResponse struct {
	RegionID    string    `json:"region_id"`
	Region      string    `json:"region"`
	Event       string    `json:"event"`
	Headline    string    `json:"headline"`
	Description string    `json:"description"`
	Level       int       `json:"level"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	ObjectName  string    `json:"object_name"`
	Symbol      string    `json:"symbol"`
}

type dwdResponse struct {
	RegionID  string               `json:"region_id"`
	FetchedAt time.Time            `json:"fetched_at"`
	Warnings  []dwdWarningResponse `json:"warnings"`
	TXEnabled bool                 `json:"tx_enabled"`
}

type dwdCache struct {
	config  dwd.Config
	mu      sync.Mutex
	data    dwdResponse
	expires time.Time
}

// registerDWD installs the read-only DWD weather API.
// There is no RF or APRS-IS transmit functionality here.
func (s *Server) registerDWD(mux *http.ServeMux) {
	s.registerDWDHistory(mux)
	cache := &dwdCache{}

	mux.HandleFunc("GET /api/dwd/warnings",
		func(w http.ResponseWriter, r *http.Request) {
			cache.mu.Lock()
			defer cache.mu.Unlock()

			now := time.Now()

			cfg, err := s.currentDWDConfig(r)
			if err != nil {
				http.Error(w, "DWD configuration unavailable", 500)
				return
			}

			if !cfg.Enabled {
				writeJSON(w, http.StatusOK, dwdResponse{
					RegionID:  cfg.RegionID,
					FetchedAt: now.UTC(),
					Warnings:  []dwdWarningResponse{},
				})
				return
			}

			if cache.config == cfg && now.Before(cache.expires) {
				writeJSON(w, http.StatusOK, cache.data)
				return
			}

			feed, err := dwd.Fetch(r.Context())
			if err != nil {
				http.Error(w,
					"DWD weather service unavailable",
					http.StatusBadGateway)
				return
			}

			result := dwdResponse{
				RegionID:  cfg.RegionID,
				FetchedAt: time.Now().UTC(),
				Warnings:  []dwdWarningResponse{},
				TXEnabled: cfg.Enabled &&
					(cfg.TXMode == dwd.TXRF ||
						cfg.TXMode == dwd.TXBoth) &&
					os.Getenv("GRAYWOLF_DWD_RF_ARMED") == "1" &&
					os.Getenv("GRAYWOLF_DWD_SOURCE") != "",
			}

			for _, a := range feed.RegionWarnings(
				cfg.RegionID,
			) {
				if a.Level < cfg.MinLevel || a.StartTime().After(now) ||
					!a.EndTime().After(now) {
					continue
				}

				table, code := byte('\\'), byte('!')

				result.Warnings = append(
					result.Warnings,
					dwdWarningResponse{
						RegionID:    cfg.RegionID,
						Region:      a.RegionName,
						Event:       a.Event,
						Headline:    a.Headline,
						Description: a.Description,
						Level:       a.Level,
						Start:       a.StartTime().UTC(),
						End:         a.EndTime().UTC(),
						ObjectName: dwd.ObjectName(
							cfg.RegionID, a,
						),
						Symbol: string([]byte{table, code}),
					},
				)
			}

			cache.data = result
			cache.config = cfg
			cache.expires = time.Now().Add(cfg.PollInterval())

			writeJSON(w, http.StatusOK, result)
		})
}

func (s *Server) currentDWDConfig(r *http.Request) (dwd.Config, error) {
	cfg := dwd.DefaultConfig()

	db, err := s.dwdDatabase()
	if err != nil {
		return cfg, err
	}

	var row dwdSettingsRow
	err = db.WithContext(r.Context()).First(&row, 1).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}

	if err := json.Unmarshal([]byte(row.Payload), &cfg); err != nil {
		return cfg, err
	}

	return cfg, cfg.Validate()
}
