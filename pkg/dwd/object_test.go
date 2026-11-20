package dwd

import (
	"strings"
	"testing"
	"time"
)

func TestBuildObject(t *testing.T) {
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

	w := Warning{
		Event:   "STURMBOEEN",
		Level:   2,
		Expires: now.Add(6 * time.Hour),
	}

	result := BuildObject(w, 48.05, 10.48, now)

	if !strings.Contains(result, "DWD-UALL") {
		t.Fatal("object name missing")
	}

	if !strings.Contains(result, "STURMBOEEN") {
		t.Fatal("warning text missing")
	}

	t.Logf("APRS object: %s", result)
}
