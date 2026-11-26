package dwdtx

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/chrissnell/graywolf/pkg/ax25"
	"github.com/chrissnell/graywolf/pkg/dwd"
	"github.com/chrissnell/graywolf/pkg/txgovernor"
)

const DefaultDestination = "APDW01"

type Result struct {
	Status string
	ID     string
	Kill   bool
}

// Adapter prepares DWD APRS objects for the existing
// Graywolf TX governor.
//
// RFEnabled must be explicitly set to true.
// A successful Submit means queued, NOT transmitted over RF.
type Adapter struct {
	Path            string
	ConfirmDispatch bool
	Sink            txgovernor.TxSink
	Source          string
	Destination     string
	Channel         uint32
	RFEnabled       bool
}

func (a *Adapter) SubmitAction(
	ctx context.Context,
	action dwd.TXAction,
) (Result, error) {
	result := Result{
		Status: "dry_run",
		ID:     action.ID,
		Kill:   action.Kill,
	}

	if err := validateAction(action); err != nil {
		return result, err
	}

	// Default: no transmission.
	if !a.RFEnabled {
		return result, nil
	}

	if a.Sink == nil {
		return result, fmt.Errorf("DWD RF sink unavailable")
	}

	if a.Channel == 0 {
		return result, fmt.Errorf("DWD RF channel not configured")
	}

	source, err := ax25.ParseAddress(
		strings.TrimSpace(a.Source),
	)
	if err != nil {
		return result, fmt.Errorf("invalid source callsign: %w", err)
	}

	destCall := strings.TrimSpace(a.Destination)
	if destCall == "" {
		destCall = DefaultDestination
	}

	dest, err := ax25.ParseAddress(destCall)
	if err != nil {
		return result, fmt.Errorf("invalid destination: %w", err)
	}

	// No digipeater path by default. The RF path must be
	// configured separately before production use.
	path, err := parsePath(a.Path, ax25.ParseAddress)
	if err != nil {
		return result, err
	}
	frame, err := ax25.NewUIFrame(
		source,
		dest,
		path,
		[]byte(action.Packet),
	)
	if err != nil {
		return result, fmt.Errorf("encode DWD AX.25 frame: %w", err)
	}

	submitSource := txgovernor.SubmitSource{
		Kind:      "dwd",
		Detail:    action.ID,
		Priority:  ax25.PriorityBeacon,
		SkipDedup: false,
	}

	var confirmation chan struct{}
	if a.ConfirmDispatch {
		submitSource.Detail = fmt.Sprintf("%s:%d", action.ID, time.Now().UnixNano())
		confirmation = make(chan struct{}, 1)
		pendingTX.Store(submitSource.Detail, confirmation)
		defer pendingTX.Delete(submitSource.Detail)
	}

	if err := a.Sink.Submit(
		ctx,
		a.Channel,
		frame,
		submitSource,
	); err != nil {
		return result, fmt.Errorf("DWD TX submission: %w", err)
	}

	result.Status = "queued"
	if a.ConfirmDispatch {
		timer := time.NewTimer(60 * time.Second)
		defer timer.Stop()
		select {
		case <-confirmation:
			result.Status = "dispatched"
		case <-ctx.Done():
			return result, ctx.Err()
		case <-timer.C:
			return result, fmt.Errorf("DWD TX confirmation timeout")
		}
	}
	return result, nil
}

func validateAction(action dwd.TXAction) error {
	if action.ID == "" {
		return fmt.Errorf("missing warning ID")
	}

	if len(action.ObjectName) != 9 {
		return fmt.Errorf("APRS object name must be 9 bytes")
	}

	info := action.Packet

	if len(info) < 12 || len(info) > 256 {
		return fmt.Errorf("invalid APRS information length")
	}

	if info[0] != ';' ||
		info[1:10] != action.ObjectName {
		return fmt.Errorf("invalid APRS object header")
	}

	expected := byte('*')
	if action.Kill {
		expected = '_'
	}

	if info[10] != expected {
		return fmt.Errorf("incorrect APRS object state")
	}

	for _, c := range []byte(info) {
		if c < 32 || c > 126 {
			return fmt.Errorf("non-ASCII APRS payload")
		}
	}

	return nil
}

var pendingTX sync.Map

func ConfirmTX(detail string) {
	if v, ok := pendingTX.Load(detail); ok {
		select {
		case v.(chan struct{}) <- struct{}{}:
		default:
		}
	}
}

func parsePath[T any](path string, parse func(string) (T, error)) ([]T, error) {
	var addresses []T
	if strings.TrimSpace(path) == "" {
		return addresses, nil
	}
	for _, part := range strings.Split(path, ",") {
		addr, err := parse(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, addr)
	}
	return addresses, nil
}
