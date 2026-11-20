package dwd

import (
	"strings"
	"testing"
	"time"
)

func TestObjectLifecycle(t *testing.T) {
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

	alert := Alert{
		Event: "WINDBOEN",
		Level: 2,
		Start: now.Add(-time.Hour).UnixMilli(),
		End:   now.Add(time.Hour).UnixMilli(),
	}

	name := ObjectName(UnterallgaeuID, alert)
	if len(name) != 9 {
		t.Fatalf("invalid object name: %q", name)
	}

	active := ObjectPacket(
		UnterallgaeuID, alert, true,
		48.05, 10.48, now,
	)

	ended := ObjectPacket(
		UnterallgaeuID, alert, false,
		48.05, 10.48, now.Add(time.Minute),
	)

	if !strings.HasPrefix(active, ";"+name+"*") {
		t.Fatalf("invalid active object: %q", active)
	}

	if !strings.HasPrefix(ended, ";"+name+"_") {
		t.Fatalf("invalid kill object: %q", ended)
	}

	t.Logf("ACTIVE: %s", active)
	t.Logf("KILL:   %s", ended)
}
