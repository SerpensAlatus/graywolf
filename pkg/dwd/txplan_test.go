package dwd

import (
	"path/filepath"
	"testing"
	"time"
)

func testTXWarning() TXWarning {
	return TXWarning{
		ID:         "warning-123",
		ObjectName: "DWD123456",
		Packet:     ";DWD123456*111111z4803.02N/01024.99E_WIND",
		Expires:    time.Now().Add(4 * time.Hour),
	}
}

func TestTXPlannerLifecycle(t *testing.T) {
	now := time.Now()
	planner := DefaultTXPlanner()
	warning := testTXWarning()

	state := TXState{}

	actions, err := planner.Plan(
		now, []TXWarning{warning}, state, true,
	)
	if err != nil || len(actions) != 1 || actions[0].Kill {
		t.Fatalf("new warning: actions=%+v err=%v", actions, err)
	}

	state.Commit(actions[0], now)

	actions, err = planner.Plan(
		now.Add(5*time.Minute),
		[]TXWarning{warning}, state, true,
	)
	if err != nil || len(actions) != 0 {
		t.Fatalf("unexpected early repeat: %+v %v", actions, err)
	}

	actions, err = planner.Plan(
		now.Add(31*time.Minute),
		[]TXWarning{warning}, state, true,
	)
	if err != nil || len(actions) != 1 {
		t.Fatalf("scheduled repeat missing: %+v %v", actions, err)
	}

	// Failed DWD fetch: no kill.
	actions, err = planner.Plan(
		now.Add(time.Hour), nil, state, false,
	)
	if err != nil || len(actions) != 0 {
		t.Fatalf("invalid snapshot caused TX: %+v %v", actions, err)
	}

	// Complete snapshot: warning disappeared.
	actions, err = planner.Plan(
		now.Add(time.Hour), nil, state, true,
	)
	if err != nil || len(actions) != 1 || !actions[0].Kill {
		t.Fatalf("kill object missing: %+v %v", actions, err)
	}

	if actions[0].Packet[10] != '_' {
		t.Fatal("invalid APRS kill flag")
	}

	state.Commit(actions[0], now.Add(time.Hour))

	if len(state.Active) != 0 {
		t.Fatal("warning not removed after committed kill")
	}
}

func TestTXStatePersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dwd-tx.json")
	state := TXState{
		Active: map[string]TXRecord{
			"test": {
				ObjectName: "DWD123456",
				Packet:     ";DWD123456*test",
			},
		},
	}

	if err := SaveTXState(path, state); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadTXState(path)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Active["test"].ObjectName != "DWD123456" {
		t.Fatal("persisted state corrupted")
	}
}
