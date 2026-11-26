package webapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/chrissnell/graywolf/pkg/dwd"
)

func dwdHistoryLimit(r *http.Request) int {
	limit, err := strconv.Atoi(
		r.URL.Query().Get("limit"),
	)

	if err != nil || limit <= 0 {
		return 100
	}

	if limit > 1000 {
		return 1000
	}

	return limit
}

func (s *Server) registerDWDHistory(mux *http.ServeMux) {

	// Permanent weather warning archive.
	mux.HandleFunc("GET /api/dwd/history",
		func(w http.ResponseWriter, r *http.Request) {

			db, err := s.dwdDatabase()
			if err != nil {
				http.Error(w, "Database unavailable", 500)
				return
			}

			query := db.WithContext(r.Context()).
				Model(&dwd.ArchiveAlert{})

			params := r.URL.Query()

			if value := params.Get("region_id"); value != "" {
				query = query.Where("region_id = ?", value)
			}

			if value := params.Get("status"); value != "" {
				query = query.Where("status = ?", value)
			}

			if value := params.Get("event"); value != "" {
				query = query.Where("event = ?", value)
			}

			if value := params.Get("level"); value != "" {
				level, err := strconv.Atoi(value)

				if err != nil || level < 1 || level > 4 {
					http.Error(w, "Invalid warning level", 400)
					return
				}

				query = query.Where("level = ?", level)
			}

			for _, field := range []string{"from", "to"} {
				value := params.Get(field)
				if value == "" {
					continue
				}

				date, err := time.Parse("2006-01-02", value)
				if err != nil {
					http.Error(w, "Invalid date", 400)
					return
				}

				if field == "from" {
					query = query.Where("start >= ?", date)
				} else {
					query = query.Where(
						"start < ?", date.AddDate(0, 0, 1),
					)
				}
			}

			offset := 0

			if value := params.Get("offset"); value != "" {
				n, err := strconv.Atoi(value)
				if err != nil || n < 0 {
					http.Error(w, "Invalid offset", 400)
					return
				}
				offset = n
			}

			var total int64

			if err := query.Count(&total).Error; err != nil {
				http.Error(w, "Archive unavailable", 500)
				return
			}

			rows := make([]dwd.ArchiveAlert, 0)

			err = query.Order("start DESC, id ASC").
				Limit(dwdHistoryLimit(r)).
				Offset(offset).
				Find(&rows).Error

			if err != nil {
				http.Error(w, "Archive query failed", 500)
				return
			}

			writeJSON(w, http.StatusOK, map[string]any{
				"total":    total,
				"limit":    dwdHistoryLimit(r),
				"offset":   offset,
				"warnings": rows,
			})
		})

	// Warning revision history.
	mux.HandleFunc("GET /api/dwd/history/revisions",
		func(w http.ResponseWriter, r *http.Request) {

			db, err := s.dwdDatabase()
			if err != nil {
				http.Error(w, "Database unavailable", 500)
				return
			}

			id := r.URL.Query().Get("id")

			if id == "" {
				http.Error(w, "Missing warning ID", 400)
				return
			}

			rows := make([]dwd.ArchiveRevision, 0)

			err = db.WithContext(r.Context()).
				Where("alert_id = ?", id).
				Order("timestamp DESC, id DESC").
				Limit(dwdHistoryLimit(r)).
				Find(&rows).Error

			if err != nil {
				http.Error(w, "Revision query failed", 500)
				return
			}

			writeJSON(w, http.StatusOK, rows)
		})

	// APRS transmission history.
	mux.HandleFunc("GET /api/dwd/history/tx",
		func(w http.ResponseWriter, r *http.Request) {

			db, err := s.dwdDatabase()
			if err != nil {
				http.Error(w, "Database unavailable", 500)
				return
			}

			query := db.WithContext(r.Context()).
				Model(&dwd.ArchiveTX{})

			if name := r.URL.Query().Get("object_name"); name != "" {
				query = query.Where("object_name = ?", name)
			}

			if status := r.URL.Query().Get("status"); status != "" {
				query = query.Where("status = ?", status)
			}

			rows := make([]dwd.ArchiveTX, 0)

			err = query.Order("timestamp DESC, id DESC").
				Limit(dwdHistoryLimit(r)).
				Find(&rows).Error

			if err != nil {
				http.Error(w, "TX history query failed", 500)
				return
			}

			writeJSON(w, http.StatusOK, rows)
		})

	// Archive statistics.
	mux.HandleFunc("GET /api/dwd/history/stats",
		func(w http.ResponseWriter, r *http.Request) {

			db, err := s.dwdDatabase()
			if err != nil {
				http.Error(w, "Database unavailable", 500)
				return
			}

			db = db.WithContext(r.Context())

			var total, recent, active, upcoming int64
			var dispatched, failed int64

			now := time.Now().UTC()

			queries := []error{
				db.Model(&dwd.ArchiveAlert{}).
					Count(&total).Error,

				db.Model(&dwd.ArchiveAlert{}).
					Where("first_seen >= ?",
						now.AddDate(0, 0, -30)).
					Count(&recent).Error,

				db.Model(&dwd.ArchiveAlert{}).
					Where("status = ? AND start <= ? AND end > ?",
						"active", now, now).
					Count(&active).Error,

				db.Model(&dwd.ArchiveAlert{}).
					Where("status = ? AND start > ?",
						"upcoming", now).
					Count(&upcoming).Error,

				db.Model(&dwd.ArchiveTX{}).
					Where("status = ?", "dispatched").
					Count(&dispatched).Error,

				db.Model(&dwd.ArchiveTX{}).
					Where("status = ?", "error").
					Count(&failed).Error,
			}

			for _, err := range queries {
				if err != nil {
					http.Error(w, "Statistics unavailable", 500)
					return
				}
			}

			type EventCount struct {
				Event string `json:"event"`
				Count int64  `json:"count"`
			}

			type LevelCount struct {
				Level int   `json:"level"`
				Count int64 `json:"count"`
			}

			events := make([]EventCount, 0)
			levels := make([]LevelCount, 0)

			err = db.Model(&dwd.ArchiveAlert{}).
				Select("event, COUNT(*) AS count").
				Group("event").
				Order("count DESC").
				Scan(&events).Error

			if err != nil {
				http.Error(w, "Event statistics failed", 500)
				return
			}

			err = db.Model(&dwd.ArchiveAlert{}).
				Select("level, COUNT(*) AS count").
				Group("level").
				Order("level ASC").
				Scan(&levels).Error

			if err != nil {
				http.Error(w, "Level statistics failed", 500)
				return
			}

			writeJSON(w, http.StatusOK, map[string]any{
				"total":         total,
				"last_30_days":  recent,
				"active":        active,
				"upcoming":      upcoming,
				"tx_dispatched": dispatched,
				"tx_errors":     failed,
				"by_event":      events,
				"by_level":      levels,
			})
		})
}
