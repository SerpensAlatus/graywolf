package dwd

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"sort"
)

const (
	ClusterRadiusKM = 2.0
	ClusterInnerKM  = 1.0
)

// ClusterPosition returns a stable display position
// for a DWD warning object.
//
// The position is derived from the APRS object name
// and remains stable across polls and restarts.
func ClusterPosition(
	position GeoPosition,
	objectName string,
) GeoPosition {

	hash := sha256.Sum256([]byte(objectName))

	angle := float64(
		binary.BigEndian.Uint32(hash[0:4]),
	) / 4294967296.0 * 2 * math.Pi

	fraction := float64(
		binary.BigEndian.Uint32(hash[4:8]),
	) / 4294967296.0

	radius := math.Sqrt(
		ClusterInnerKM*ClusterInnerKM +
			fraction*(ClusterRadiusKM*ClusterRadiusKM-
				ClusterInnerKM*ClusterInnerKM),
	)

	north := radius * math.Cos(angle)
	east := radius * math.Sin(angle)

	latitude := position.Latitude * math.Pi / 180.0

	position.Latitude += north / 111.32
	position.Longitude += east /
		(111.32 * math.Cos(latitude))

	return position
}

const ClusterMinDistanceKM = 1.0

// ClusterDistanceKM calculates the distance between
// two nearby geographic positions.
func ClusterDistanceKM(a, b GeoPosition) float64 {
	lat := (a.Latitude + b.Latitude) / 2 *
		math.Pi / 180

	north := (a.Latitude - b.Latitude) * 111.32
	east := (a.Longitude - b.Longitude) *
		111.32 * math.Cos(lat)

	return math.Hypot(north, east)
}

// AllocateClusterPositions preserves existing positions
// and assigns free positions to new warning objects.
func AllocateClusterPositions(
	center GeoPosition,
	names []string,
	history History,
) map[string]GeoPosition {

	result := make(map[string]GeoPosition)
	occupied := make([]GeoPosition, 0)

	ordered := append([]string(nil), names...)
	sort.Strings(ordered)

	free := func(p GeoPosition) bool {
		for _, old := range occupied {
			if ClusterDistanceKM(p, old) <
				ClusterMinDistanceKM+0.05 {
				return false
			}
		}
		return true
	}

	reserve := func(name string, p GeoPosition) {
		result[name] = p
		occupied = append(occupied, p)
	}

	// Reserve recently cleared objects.
	for _, entry := range history {
		if entry.RegionID != center.RegionID ||
			entry.ClearedAt.IsZero() {
			continue
		}

		p := center
		p.Latitude = entry.Latitude
		p.Longitude = entry.Longitude
		occupied = append(occupied, p)
	}

	// Preserve previously allocated active positions.
	for _, name := range ordered {
		entry, ok := history[name]
		if !ok || entry.RegionID != center.RegionID ||
			!entry.ClearedAt.IsZero() {
			continue
		}

		p := center
		p.Latitude = entry.Latitude
		p.Longitude = entry.Longitude

		if ClusterDistanceKM(center, p) <= 20 &&
			free(p) {
			reserve(name, p)
		}
	}

	// Allocate positions for remaining objects.
	for _, name := range ordered {
		if _, ok := result[name]; ok {
			continue
		}

		if free(center) {
			reserve(name, center)
			continue
		}

		p := ClusterPosition(center, name)
		if free(p) {
			reserve(name, p)
			continue
		}

		// Expand concentric rings when necessary.
		base := ClusterPosition(center, name)

		angle := math.Atan2(
			(base.Longitude-center.Longitude)*
				math.Cos(center.Latitude*math.Pi/180),
			base.Latitude-center.Latitude,
		)

		found := false

		for ring := 1; !found; ring++ {
			radius := float64(ring) * 1.25
			slots := ring * 6

			for slot := 0; slot < slots; slot++ {
				theta := angle +
					2*math.Pi*float64(slot)/float64(slots)

				p = center
				p.Latitude += radius *
					math.Cos(theta) / 111.32

				p.Longitude += radius *
					math.Sin(theta) /
					(111.32 *
						math.Cos(center.Latitude*math.Pi/180))

				if free(p) {
					reserve(name, p)
					found = true
					break
				}
			}
		}
	}

	return result
}
