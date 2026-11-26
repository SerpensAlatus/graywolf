package webapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/chrissnell/graywolf/pkg/dwd"
	"gorm.io/gorm"
)

type dwdSettingsRow struct {
	ID      uint   `gorm:"primaryKey"`
	Payload string `gorm:"type:text;not null"`
}

func (dwdSettingsRow) TableName() string {
	return "dwd_settings"
}

var dwdSchemaOnce sync.Once
var dwdSchemaError error

func (s *Server) dwdDatabase() (*gorm.DB, error) {
	db := s.store.DB()
	dwdSchemaOnce.Do(func() {
		dwdSchemaError = db.AutoMigrate(&dwdSettingsRow{})
	})
	return db, dwdSchemaError
}

func (s *Server) registerDWDConfig(mux *http.ServeMux) {
	mux.HandleFunc("/api/dwd/test", s.handleDWDTest)

	mux.HandleFunc("/api/dwd/config", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodPut {
			w.Header().Set("Allow", "GET, PUT")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		db, err := s.dwdDatabase()
		if err != nil {
			http.Error(w, "DWD database unavailable", http.StatusInternalServerError)
			return
		}

		switch r.Method {
		case http.MethodGet:
			var row dwdSettingsRow
			err := db.WithContext(r.Context()).First(&row, 1).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				writeJSON(w, http.StatusOK, dwd.DefaultConfig())
				return
			}
			if err != nil {
				http.Error(w, "cannot read DWD settings", http.StatusInternalServerError)
				return
			}

			cfg := dwd.DefaultConfig()
			if err := json.Unmarshal([]byte(row.Payload), &cfg); err != nil {
				http.Error(w, "stored DWD settings invalid", http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, cfg)

		case http.MethodPut:
			r.Body = http.MaxBytesReader(w, r.Body, 16384)
			defer r.Body.Close()

			cfg := dwd.DefaultConfig()
			decoder := json.NewDecoder(r.Body)
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&cfg); err != nil {
				http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
				return
			}
			if err := cfg.Validate(); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			payload, err := json.Marshal(cfg)
			if err != nil {
				http.Error(w, "cannot encode settings", http.StatusInternalServerError)
				return
			}

			err = db.WithContext(r.Context()).Save(&dwdSettingsRow{
				ID:      1,
				Payload: string(payload),
			}).Error
			if err != nil {
				http.Error(w, "cannot save DWD settings", http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, cfg)
		}
	})
}

var dwdTestMu sync.Mutex
var dwdLastTest time.Time

func (s *Server) SetDWDTest(fn func(context.Context, bool) error) {
	s.dwdTestFn = fn
}

func (s *Server) handleDWDTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", 405)
		return
	}

	if s.dwdTestFn == nil {
		http.Error(w, "DWD test unavailable", 503)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	defer r.Body.Close()

	var req struct {
		Kill bool `json:"kill"`
	}

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid test request", 400)
		return
	}

	dwdTestMu.Lock()
	defer dwdTestMu.Unlock()

	if time.Since(dwdLastTest) < 30*time.Second {
		http.Error(w, "please wait 30 seconds between tests", 429)
		return
	}

	dwdLastTest = time.Now()

	if err := s.dwdTestFn(r.Context(), req.Kill); err != nil {
		http.Error(w, err.Error(), 503)
		return
	}

	writeJSON(w, 200, map[string]string{
		"status": "dispatched",
	})
}
