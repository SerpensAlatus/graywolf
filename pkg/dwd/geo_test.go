package dwd

import (
	"encoding/json"
	"testing"
)

func TestRepresentativePoint(t *testing.T) {
	geometry := [][][]float64{
		{
			{10, 48}, {12, 48},
			{12, 50}, {10, 50}, {10, 48},
		},
		{
			{10.8, 48.8}, {11.2, 48.8},
			{11.2, 49.2}, {10.8, 49.2},
			{10.8, 48.8},
		},
	}

	data, _ := json.Marshal(geometry)

	p, ok := representativePoint("Polygon", data)
	if !ok {
		t.Fatal("no representative point")
	}

	if !insidePolygon(p, geometry) {
		t.Fatalf("point outside polygon: %+v", p)
	}
}

func TestInvalidCountyID(t *testing.T) {
	for _, id := range []string{
		"", "123", "809778000", "109778000' OR 1=1",
	} {
		if ValidCountyID(id) {
			t.Fatalf("accepted invalid ID: %s", id)
		}
	}
}

func TestValidCountyID(t *testing.T) {
	if !ValidCountyID("109778000") {
		t.Fatal("Unterallgaeu ID rejected")
	}
}
