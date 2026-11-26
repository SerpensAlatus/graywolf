package dwd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const DWDGeoServer = "https://maps.dwd.de/geoserver/dwd/ows"

var countyIDPattern = regexp.MustCompile(`^1[0-9]{8}$`)

// GeoPosition describes a representative point inside a DWD warning area.
type GeoPosition struct {
	RegionID  string  `json:"region_id"`
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Source    string  `json:"source"`
}

type geoFeatureCollection struct {
	Type     string       `json:"type"`
	Features []geoFeature `json:"features"`
}

type geoFeature struct {
	Properties struct {
		WarnCellID json.Number `json:"WARNCELLID"`
		Name       string      `json:"NAME"`
	} `json:"properties"`
	Geometry struct {
		Type        string          `json:"type"`
		Coordinates json.RawMessage `json:"coordinates"`
	} `json:"geometry"`
}

type geoPoint struct {
	X float64
	Y float64
}

// LookupCountyPosition returns a point inside the county.
// It does not invent coordinates if the DWD has no valid geometry.
func LookupCountyPosition(
	ctx context.Context,
	regionID string,
) (GeoPosition, error) {
	return LookupCountyPositionWithClient(
		ctx, regionID, DWDGeoServer,
		&http.Client{Timeout: 25 * time.Second},
	)
}

func LookupCountyPositionWithClient(
	ctx context.Context,
	regionID, endpoint string,
	client *http.Client,
) (GeoPosition, error) {
	if !countyIDPattern.MatchString(regionID) {
		return GeoPosition{}, fmt.Errorf(
			"unsupported county WarnCellID: %q", regionID,
		)
	}

	params := url.Values{}
	params.Set("service", "WFS")
	params.Set("version", "2.0.0")
	params.Set("request", "GetFeature")
	params.Set("typeName", "dwd:Warngebiete_Kreise")
	params.Set("outputFormat", "application/json")
	params.Set("srsName", "EPSG:4326")
	params.Set("CQL_FILTER", "WARNCELLID='"+regionID+"'")

	requestURL := endpoint + "?" + params.Encode()

	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, requestURL, nil,
	)
	if err != nil {
		return GeoPosition{}, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return GeoPosition{}, fmt.Errorf("DWD WFS request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return GeoPosition{}, fmt.Errorf(
			"DWD WFS returned HTTP %d", resp.StatusCode,
		)
	}

	limited := io.LimitReader(resp.Body, 12<<20)
	decoder := json.NewDecoder(limited)
	decoder.UseNumber()

	var collection geoFeatureCollection
	if err := decoder.Decode(&collection); err != nil {
		return GeoPosition{}, fmt.Errorf(
			"invalid DWD GeoJSON: %w", err,
		)
	}

	for _, feature := range collection.Features {
		if feature.Properties.WarnCellID.String() != regionID {
			continue
		}

		p, ok := representativePoint(
			feature.Geometry.Type,
			feature.Geometry.Coordinates,
		)
		if !ok {
			continue
		}

		if p.Y < 47 || p.Y > 56 || p.X < 5 || p.X > 16 {
			return GeoPosition{}, fmt.Errorf(
				"coordinates outside Germany: %.6f, %.6f",
				p.Y, p.X,
			)
		}

		return GeoPosition{
			RegionID:  regionID,
			Name:      feature.Properties.Name,
			Latitude:  p.Y,
			Longitude: p.X,
			Source:    "DWD WFS Warngebiete_Kreise",
		}, nil
	}

	return GeoPosition{}, fmt.Errorf(
		"no matching DWD county geometry for %s", regionID,
	)
}

func representativePoint(
	geometryType string,
	raw json.RawMessage,
) (geoPoint, bool) {
	var polygons [][][][]float64

	switch geometryType {
	case "Polygon":
		var polygon [][][]float64
		if err := json.Unmarshal(raw, &polygon); err != nil {
			return geoPoint{}, false
		}
		polygons = append(polygons, polygon)

	case "MultiPolygon":
		if err := json.Unmarshal(raw, &polygons); err != nil {
			return geoPoint{}, false
		}

	default:
		return geoPoint{}, false
	}

	bestScore := -1.0
	var best geoPoint

	for _, polygon := range polygons {
		if len(polygon) == 0 || len(polygon[0]) < 3 {
			continue
		}

		outer := polygon[0]
		minX, maxX := math.Inf(1), math.Inf(-1)
		minY, maxY := math.Inf(1), math.Inf(-1)

		for _, xy := range outer {
			if len(xy) < 2 {
				continue
			}
			minX = math.Min(minX, xy[0])
			maxX = math.Max(maxX, xy[0])
			minY = math.Min(minY, xy[1])
			maxY = math.Max(maxY, xy[1])
		}

		if !(minX < maxX && minY < maxY) {
			continue
		}

		// Scan horizontal lines through the actual polygon.
		// Candidate points must lie inside the outer ring
		// and outside any holes.
		for step := 1; step < 50; step++ {
			y := minY + (maxY-minY)*float64(step)/50

			xs := scanlineIntersections(outer, y)
			for i := 0; i+1 < len(xs); i += 2 {
				left, right := xs[i], xs[i+1]

				for _, fraction := range []float64{
					0.25, 0.5, 0.75,
				} {
					p := geoPoint{
						X: left + (right-left)*fraction,
						Y: y,
					}

					if !insidePolygon(p, polygon) {
						continue
					}

					score := minimumEdgeDistance(p, polygon)
					if score > bestScore {
						bestScore = score
						best = p
					}
				}
			}
		}
	}

	return best, bestScore >= 0
}

func scanlineIntersections(
	ring [][]float64, y float64,
) []float64 {
	var xs []float64

	for i := range ring {
		a := ring[i]
		b := ring[(i+1)%len(ring)]
		if len(a) < 2 || len(b) < 2 {
			continue
		}

		if (a[1] > y) == (b[1] > y) {
			continue
		}

		x := a[0] +
			(y-a[1])*(b[0]-a[0])/(b[1]-a[1])
		xs = append(xs, x)
	}

	// The intersection count is normally small; insertion sort
	// avoids adding another dependency.
	for i := 1; i < len(xs); i++ {
		for j := i; j > 0 && xs[j] < xs[j-1]; j-- {
			xs[j], xs[j-1] = xs[j-1], xs[j]
		}
	}

	return xs
}

func pointInRing(p geoPoint, ring [][]float64) bool {
	inside := false

	for i, j := 0, len(ring)-1; i < len(ring); i++ {
		a, b := ring[i], ring[j]
		j = i

		if len(a) < 2 || len(b) < 2 {
			continue
		}

		if (a[1] > p.Y) != (b[1] > p.Y) &&
			p.X < (b[0]-a[0])*(p.Y-a[1])/
				(b[1]-a[1])+a[0] {
			inside = !inside
		}
	}

	return inside
}

func insidePolygon(p geoPoint, polygon [][][]float64) bool {
	if len(polygon) == 0 ||
		!pointInRing(p, polygon[0]) {
		return false
	}

	for _, hole := range polygon[1:] {
		if pointInRing(p, hole) {
			return false
		}
	}

	return true
}

func minimumEdgeDistance(
	p geoPoint, polygon [][][]float64,
) float64 {
	best := math.Inf(1)

	for _, ring := range polygon {
		for i := range ring {
			a := ring[i]
			b := ring[(i+1)%len(ring)]
			if len(a) < 2 || len(b) < 2 {
				continue
			}

			dx, dy := b[0]-a[0], b[1]-a[1]
			denom := dx*dx + dy*dy

			var t float64
			if denom > 0 {
				t = ((p.X-a[0])*dx +
					(p.Y-a[1])*dy) / denom
				t = math.Max(0, math.Min(1, t))
			}

			x := a[0] + t*dx
			y := a[1] + t*dy
			d := math.Hypot(p.X-x, p.Y-y)

			best = math.Min(best, d)
		}
	}

	return best
}

// ValidCountyID checks the format of a DWD county WarnCellID.
func ValidCountyID(id string) bool {
	if !countyIDPattern.MatchString(id) {
		return false
	}
	_, err := strconv.ParseUint(id, 10, 64)
	return err == nil && strings.HasPrefix(id, "1")
}
