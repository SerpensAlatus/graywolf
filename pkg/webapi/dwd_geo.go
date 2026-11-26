package webapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/chrissnell/graywolf/pkg/dwd"
)

type dwdGeoCacheEntry struct {
	Position dwd.GeoPosition
	Expires  time.Time
}

var dwdGeoCache = struct {
	sync.RWMutex
	Entries map[string]dwdGeoCacheEntry
}{
	Entries: make(map[string]dwdGeoCacheEntry),
}

// dwdGeoPosition returns a cached geographical position.
// Successfully resolved positions are cached for 24 hours.
func dwdGeoPosition(
	ctx context.Context,
	regionID string,
) (dwd.GeoPosition, error) {
	now := time.Now()

	dwdGeoCache.RLock()
	entry, found := dwdGeoCache.Entries[regionID]
	dwdGeoCache.RUnlock()

	if found && now.Before(entry.Expires) {
		return entry.Position, nil
	}

	position, err := dwd.LookupCountyPosition(ctx, regionID)
	if err != nil {
		return dwd.GeoPosition{}, err
	}

	dwdGeoCache.Lock()
	dwdGeoCache.Entries[regionID] = dwdGeoCacheEntry{
		Position: position,
		Expires:  time.Now().Add(24 * time.Hour),
	}
	dwdGeoCache.Unlock()

	return position, nil
}

func (s *Server) registerDWDGeo(mux *http.ServeMux) {
	mux.HandleFunc("/api/dwd/geo", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(
				w,
				"method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		regionID := strings.TrimSpace(
			r.URL.Query().Get("region_id"),
		)

		if !dwd.ValidCountyID(regionID) {
			http.Error(
				w,
				"invalid DWD county WarnCellID",
				http.StatusBadRequest,
			)
			return
		}

		ctx, cancel := context.WithTimeout(
			r.Context(), 30*time.Second,
		)
		defer cancel()

		position, err := dwdGeoPosition(ctx, regionID)
		if err != nil {
			http.Error(
				w,
				"DWD geographic position unavailable: "+err.Error(),
				http.StatusBadGateway,
			)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "private, max-age=300")

		if err := json.NewEncoder(w).Encode(position); err != nil {
			return
		}
	})
}
