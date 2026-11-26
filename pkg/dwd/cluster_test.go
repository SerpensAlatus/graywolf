package dwd

import (
	"fmt"
	"testing"
)

func TestClusterMinimumDistance(t *testing.T) {
	center := GeoPosition{
		RegionID:  UnterallgaeuID,
		Latitude:  48.05,
		Longitude: 10.48,
	}

	names := make([]string, 12)

	for i := range names {
		names[i] = fmt.Sprintf("D%08X", i)
	}

	positions := AllocateClusterPositions(
		center, names, nil,
	)

	if len(positions) != len(names) {
		t.Fatal("missing cluster positions")
	}

	for i, a := range names {
		for _, b := range names[i+1:] {
			distance := ClusterDistanceKM(
				positions[a], positions[b],
			)

			if distance < ClusterMinDistanceKM {
				t.Fatalf(
					"%s / %s: distance %.3f km",
					a, b, distance,
				)
			}
		}
	}

	t.Log("All 12 objects have sufficient distance")
}

func TestClusterPositionPersistence(t *testing.T) {
	center := GeoPosition{
		RegionID:  UnterallgaeuID,
		Latitude:  48.05,
		Longitude: 10.48,
	}

	names := []string{
		"D00000001",
		"D00000002",
		"D00000003",
	}

	first := AllocateClusterPositions(
		center, names, nil,
	)

	history := make(History)

	for name, p := range first {
		history[name] = HistoryEntry{
			RegionID:   center.RegionID,
			ObjectName: name,
			Latitude:   p.Latitude,
			Longitude:  p.Longitude,
		}
	}

	names = append(names, "D00000000")

	second := AllocateClusterPositions(
		center, names, history,
	)

	for name, p := range first {
		q := second[name]

		if p.Latitude != q.Latitude ||
			p.Longitude != q.Longitude {
			t.Fatalf("position moved: %s", name)
		}
	}

	t.Log("Existing positions remain stable")
}

func TestClusterSingleWarning(t *testing.T) {
	center := GeoPosition{
		RegionID:  UnterallgaeuID,
		Latitude:  48.05,
		Longitude: 10.48,
	}

	positions := AllocateClusterPositions(
		center, []string{"D00000001"}, nil,
	)

	if ClusterDistanceKM(
		center, positions["D00000001"],
	) > 0.001 {
		t.Fatal("single warning not centered")
	}

	t.Log("Single warning correctly centered")
}
