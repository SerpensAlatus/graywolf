package webapi

import (
	"encoding/json"
	"fmt"
	"github.com/chrissnell/graywolf/pkg/dwdtx"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/chrissnell/graywolf/pkg/dwd"
)

type dwdMapFeatureCollection struct {
	Type     string          `json:"type"`
	Features []dwdMapFeature `json:"features"`
}

type dwdMapGeometry struct {
	Type        string     `json:"type"`
	Coordinates [2]float64 `json:"coordinates"`
}

type dwdMapFeature struct {
	Type       string         `json:"type"`
	ID         string         `json:"id"`
	Geometry   dwdMapGeometry `json:"geometry"`
	Properties map[string]any `json:"properties"`
}

// registerDWDMap provides positioned DWD warnings as GeoJSON.
//
// It uses the existing warning handler, ensuring the dashboard
// and map share the same warning data.
//
// No packets are transmitted here.
func (s *Server) registerDWDMap(mux *http.ServeMux) {
	mux.HandleFunc("/api/dwd/geojson", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Ask the existing DWD API for its warning data,
		// without opening another network connection to Graywolf.
		internalRequest := httptest.NewRequest(
			http.MethodGet,
			"/api/dwd/warnings",
			nil,
		).WithContext(r.Context())

		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, internalRequest)

		result := recorder.Result()
		defer result.Body.Close()

		if result.StatusCode != http.StatusOK {
			http.Error(
				w,
				fmt.Sprintf(
					"DWD warnings unavailable: HTTP %d",
					result.StatusCode,
				),
				http.StatusBadGateway,
			)
			return
		}

		var response struct {
			Warnings []map[string]any `json:"warnings"`
		}

		decoder := json.NewDecoder(
			http.MaxBytesReader(w, result.Body, 2<<20),
		)

		if err := decoder.Decode(&response); err != nil {
			http.Error(
				w,
				"invalid DWD warning response",
				http.StatusBadGateway,
			)
			return
		}

		collection := dwdMapFeatureCollection{
			Type:     "FeatureCollection",
			Features: make([]dwdMapFeature, 0),
		}

		cfg, err := s.currentDWDConfig(r)
		if err != nil {
			http.Error(w, "DWD configuration unavailable", 500)
			return
		}

		history, err := dwd.LoadHistory(
			dwdtx.DefaultStatePath() + ".history.json",
		)
		if err != nil {
			http.Error(w, "DWD history unavailable", 500)
			return
		}

		positions := make(map[string]dwd.GeoPosition)

		for _, warning := range response.Warnings {
			name, _ := warning["object_name"].(string)
			if entry, ok := history[name]; ok &&
				!entry.ClearedAt.IsZero() {
				continue
			}
			regionID, _ := warning["region_id"].(string)

			// Current warning API uses Unterallgaeu as
			// its fixed default region.
			if regionID == "" {
				http.Error(w, "DWD region missing", http.StatusBadGateway)
				return
			}

			if !dwd.ValidCountyID(regionID) {
				http.Error(
					w,
					"unsupported DWD region in warning response",
					http.StatusBadGateway,
				)
				return
			}

			position, found := positions[regionID]

			if !found {
				var err error

				position, err = dwdGeoPosition(
					r.Context(),
					regionID,
				)

				if err != nil {
					http.Error(
						w,
						"DWD geometry unavailable: "+err.Error(),
						http.StatusBadGateway,
					)
					return
				}

				positions[regionID] = position
			}

			objectName, _ := warning["object_name"].(string)

			if strings.TrimSpace(objectName) == "" {
				http.Error(
					w,
					"DWD object name missing",
					http.StatusBadGateway,
				)
				return
			}

			// Copy warning properties and add geographic context.
			clustered := dwd.ClusterPosition(position, objectName)

			if entry, ok := history[objectName]; ok &&
				entry.RegionID == regionID &&
				entry.ClearedAt.IsZero() {

				clustered.Latitude = entry.Latitude
				clustered.Longitude = entry.Longitude
			}

			properties := make(map[string]any)

			for key, value := range warning {
				properties[key] = value
			}

			properties["region_id"] = regionID
			properties["region_name"] = position.Name
			properties["source"] = position.Source
			properties["dwd_warning"] = true
			properties["status"] = "active"

			collection.Features = append(
				collection.Features,
				dwdMapFeature{
					Type: "Feature",
					ID:   objectName,
					Geometry: dwdMapGeometry{
						Type: "Point",
						Coordinates: [2]float64{
							clustered.Longitude,
							clustered.Latitude,
						},
					},
					Properties: properties,
				},
			)
		}

		// Include recently cleared warnings in the map.
		if cfg.Enabled && cfg.ShowMap {
			now := time.Now().UTC()

			for _, entry := range history {
				if entry.RegionID != cfg.RegionID ||
					entry.ClearedAt.IsZero() {
					continue
				}

				removeAt := entry.ClearedAt.Add(
					cfg.ClearRetention(),
				)

				if !now.Before(removeAt) {
					continue
				}

				collection.Features = append(
					collection.Features,
					dwdMapFeature{
						Type: "Feature",
						ID:   entry.ObjectName,
						Geometry: dwdMapGeometry{
							Type: "Point",
							Coordinates: [2]float64{
								entry.Longitude,
								entry.Latitude,
							},
						},
						Properties: map[string]any{
							"region_id":   entry.RegionID,
							"object_name": entry.ObjectName,
							"event":       entry.Event,
							"headline":    entry.Headline,
							"description": entry.Description,
							"level":       entry.Level,
							"start":       entry.Start,
							"end":         entry.End,
							"status":      "cleared",
							"cleared_at":  entry.ClearedAt,
							"remove_at":   removeAt,
							"dwd_warning": true,
						},
					},
				)
			}
		}

		w.Header().Set(
			"Content-Type",
			"application/geo+json; charset=utf-8",
		)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set(
			"X-DWD-Generated",
			time.Now().UTC().Format(time.RFC3339),
		)

		_ = json.NewEncoder(w).Encode(collection)
	})
}
