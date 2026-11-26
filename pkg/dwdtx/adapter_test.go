package dwdtx

import (
	"context"
	"errors"
	"testing"

	"github.com/chrissnell/graywolf/pkg/ax25"
	"github.com/chrissnell/graywolf/pkg/dwd"
	"github.com/chrissnell/graywolf/pkg/txgovernor"
)

type fakeSink struct {
	Calls int
	Err   error
}

func (f *fakeSink) Submit(
	ctx context.Context,
	channel uint32,
	frame *ax25.Frame,
	src txgovernor.SubmitSource,
) error {
	f.Calls++
	if channel != 5 {
		return errors.New("unexpected channel")
	}
	if frame == nil {
		return errors.New("nil frame")
	}
	if src.Kind != "dwd" {
		return errors.New("unexpected source kind")
	}
	return f.Err
}

func testAction() dwd.TXAction {
	return dwd.TXAction{
		ID:         "warning-123",
		ObjectName: "DWD123456",
		Packet:     ";DWD123456*111111z4803.02N/01024.99E_WIND",
	}
}

func TestDryRunNeverSubmits(t *testing.T) {
	sink := &fakeSink{}

	adapter := Adapter{
		Sink:      sink,
		Source:    "DG2GSV-10",
		Channel:   5,
		RFEnabled: false,
	}

	result, err := adapter.SubmitAction(
		context.Background(),
		testAction(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Status != "dry_run" || sink.Calls != 0 {
		t.Fatalf("unsafe dry run: %+v calls=%d",
			result, sink.Calls)
	}
}

func TestRFQueueSubmission(t *testing.T) {
	sink := &fakeSink{}

	adapter := Adapter{
		Sink:      sink,
		Source:    "DG2GSV-10",
		Channel:   5,
		RFEnabled: true,
	}

	result, err := adapter.SubmitAction(
		context.Background(),
		testAction(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Status != "queued" || sink.Calls != 1 {
		t.Fatalf("unexpected submission: %+v calls=%d",
			result, sink.Calls)
	}
}

func TestRejectedSubmission(t *testing.T) {
	sink := &fakeSink{
		Err: errors.New("queue full"),
	}

	adapter := Adapter{
		Sink:      sink,
		Source:    "DG2GSV-10",
		Channel:   5,
		RFEnabled: true,
	}

	result, err := adapter.SubmitAction(
		context.Background(),
		testAction(),
	)

	if err == nil || result.Status == "queued" {
		t.Fatal("failed submission reported as queued")
	}
}

func TestKillObject(t *testing.T) {
	sink := &fakeSink{}

	action := testAction()
	action.Packet = ";DWD123456_111111z4803.02N/01024.99E_WIND"
	action.Kill = true

	adapter := Adapter{
		Sink:      sink,
		Source:    "DG2GSV-10",
		Channel:   5,
		RFEnabled: true,
	}

	result, err := adapter.SubmitAction(
		context.Background(),
		action,
	)

	if err != nil || !result.Kill || sink.Calls != 1 {
		t.Fatalf("kill submission failed: %+v %v",
			result, err)
	}
}
