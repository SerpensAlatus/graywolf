package dwdtx

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/chrissnell/graywolf/pkg/dwd"
)

// ConfigLoader supplies the current settings on every cycle.
// Changes can therefore take effect without restarting the worker.
type ConfigLoader func(context.Context) (dwd.Config, error)

type Worker struct {
	LoadConfig ConfigLoader
	Archive    *dwd.Archive
	Adapter    *Adapter
	StatePath  string
	Logger     *slog.Logger

	// Independent safety lock. Must remain false until
	// the complete RF integration has been verified.
	RFArmed bool

	Fetch func(context.Context) (*dwd.Feed, error)
	Geo   func(context.Context, string) (dwd.GeoPosition, error)

	Now func() time.Time
}

type CycleResult struct {
	Warnings int
	Planned  int
	Queued   int
	DryRun   int
}

func (w *Worker) defaults() {
	if w.Logger == nil {
		w.Logger = slog.Default()
	}
	if w.Fetch == nil {
		w.Fetch = dwd.Fetch
	}
	if w.Geo == nil {
		w.Geo = dwd.LookupCountyPosition
	}
	if w.Now == nil {
		w.Now = time.Now
	}
}

// Cycle runs one complete DWD check.
// Failed or incomplete snapshots never trigger withdrawals.
func (w *Worker) Cycle(
	ctx context.Context,
) (CycleResult, error) {
	var result CycleResult

	w.defaults()

	if w.LoadConfig == nil {
		return result, fmt.Errorf("DWD config loader missing")
	}
	if w.StatePath == "" {
		return result, fmt.Errorf("DWD TX state path missing")
	}

	cfg, err := w.LoadConfig(ctx)
	if err != nil {
		return result, fmt.Errorf("load DWD config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return result, err
	}

	if !cfg.Enabled {
		return result, nil
	}

	now := w.Now().UTC()

	feed, err := w.getFeed(ctx)
	if err != nil {
		return result, fmt.Errorf("DWD fetch: %w", err)
	}
	if feed == nil || feed.Warnings == nil {
		return result, fmt.Errorf("incomplete DWD snapshot")
	}

	// Archive all warning levels independently of RF.
	if w.Archive != nil {
		if err := w.Archive.RecordSnapshot(
			ctx, feed, cfg.RegionID, now,
		); err != nil {
			w.Logger.Error(
				"DWD archive snapshot failed",
				"err", err,
			)
		}
	}

	// A matching position is required only when an active
	// warning actually needs an APRS object.
	needsPosition := false
	for _, alert := range feed.RegionWarnings(cfg.RegionID) {
		if alert.Level >= cfg.MinLevel &&
			!alert.StartTime().After(now) &&
			alert.EndTime().After(now) {
			needsPosition = true
			break
		}
	}

	historyPath := w.StatePath + ".history.json"

	history, err := dwd.LoadHistory(historyPath)
	if err != nil {
		return result, fmt.Errorf(
			"read DWD history: %w", err,
		)
	}

	var allocated map[string]dwd.GeoPosition
	var warnings []dwd.TXWarning
	var historyPosition dwd.GeoPosition

	if needsPosition {
		position, err := w.getGeo(ctx, cfg.RegionID)
		if err != nil {
			return result, fmt.Errorf("DWD geometry: %w", err)
		}

		historyPosition = position

		var names []string

		for _, alert := range feed.RegionWarnings(cfg.RegionID) {
			if alert.Level >= cfg.MinLevel &&
				!alert.StartTime().After(now) &&
				alert.EndTime().After(now) {

				names = append(
					names,
					dwd.ObjectName(cfg.RegionID, alert),
				)
			}
		}

		allocationHistory := make(dwd.History)
		eligible := make(map[string]bool)

		for _, name := range names {
			eligible[name] = true
		}

		for id, entry := range history {
			if entry.ClearedAt.IsZero() && !eligible[id] {
				entry.ClearedAt = now
			}
			allocationHistory[id] = entry
		}

		allocated = dwd.AllocateClusterPositions(
			position, names, allocationHistory,
		)

		warnings, err = dwd.PrepareTXWarnings(
			feed, cfg, position, now, allocated,
		)
		if err != nil {
			return result, fmt.Errorf("DWD APRS objects: %w", err)
		}
	}

	result.Warnings = len(warnings)

	state, err := dwd.LoadTXState(w.StatePath)
	if err != nil {
		return result, fmt.Errorf("read TX state: %w", err)
	}

	dwd.UpdateHistory(
		history, feed, cfg, historyPosition, now, allocated,
	)

	// Only records with a known weather lifecycle may
	// be automatically withdrawn.
	planningState := dwd.TXState{
		Active: make(map[string]dwd.TXRecord),
	}

	for id, entry := range history {
		old, transmitted := state.Active[id]

		if entry.ClearedAt.IsZero() {
			// Active warnings must never be withdrawn
			// because the region or minimum level changed.
			// Current eligible warnings are added below.
			continue
		}

		removeAt := entry.ClearedAt.Add(cfg.ClearRetention())

		if transmitted {
			planningState.Active[id] = old
		}

		if now.Before(removeAt) {
			// Only announce all-clear over RF for objects
			// that were previously transmitted.
			if transmitted {
				warnings = append(warnings, dwd.TXWarning{
					ID:         id,
					ObjectName: entry.ObjectName,
					Packet:     entry.ClearPacket(),
					Expires:    removeAt,
				})
			}
		} else if !transmitted {
			delete(history, id)
		}
	}

	// Existing active warnings are included even when
	// migrating a V4 state file.
	for _, warning := range warnings {
		if old, ok := state.Active[warning.ID]; ok {
			planningState.Active[warning.ID] = old
		}
	}

	if err := dwd.SaveHistory(historyPath, history); err != nil {
		return result, fmt.Errorf("save DWD history: %w", err)
	}

	planner := dwd.DefaultTXPlanner()
	planner.DisableKills = !cfg.KillObjects
	if cfg.TXRepeatMin >= 30 {
		planner.RepeatInterval = time.Duration(cfg.TXRepeatMin) * time.Minute
	}
	if cfg.TXMaxPerCycle >= 1 && cfg.TXMaxPerCycle <= 2 {
		planner.MaxPerCycle = cfg.TXMaxPerCycle
	}

	actions, err := planner.Plan(
		now, warnings, planningState, true,
	)
	if err != nil {
		return result, fmt.Errorf("plan DWD TX: %w", err)
	}

	result.Planned = len(actions)

	if w.Adapter == nil {
		return result, fmt.Errorf("DWD TX adapter missing")
	}

	// Settings alone never arm RF.
	allowed := w.RFArmed &&
		(cfg.TXMode == dwd.TXRF ||
			cfg.TXMode == dwd.TXBoth)

	adapter := *w.Adapter
	adapter.RFEnabled = allowed
	adapter.Channel = cfg.TXChannel
	adapter.Path = cfg.TXPath

	for _, action := range actions {
		submission, err := adapter.SubmitAction(ctx, action)

		if w.Archive != nil {
			status := "error"

			if err == nil {
				status = submission.Status
			}

			if logErr := w.Archive.RecordTX(
				ctx,
				action,
				status,
				err,
				w.Now().UTC(),
			); logErr != nil {
				w.Logger.Error(
					"DWD TX archive failed",
					"err", logErr,
				)
			}
		}
		if err != nil {
			return result, fmt.Errorf(
				"DWD object %s: %w",
				action.ObjectName, err,
			)
		}

		w.Logger.Info(
			"DWD TX action",
			"object", action.ObjectName,
			"reason", action.Reason,
			"kill", action.Kill,
			"status", submission.Status,
		)

		switch submission.Status {
		case "dry_run":
			result.DryRun++

		case "queued":
			result.Queued++
			continue
		case "dispatched":
			state.Commit(action, w.Now().UTC())

			if err := dwd.SaveTXState(
				w.StatePath, state,
			); err != nil {
				return result, fmt.Errorf(
					"save DWD TX state: %w", err,
				)
			}
			result.Queued++

		default:
			return result, fmt.Errorf(
				"unexpected TX status %q",
				submission.Status,
			)
		}
	}

	return result, nil
}

func (w *Worker) getFeed(ctx context.Context) (*dwd.Feed, error) {
	if w.Fetch != nil {
		return w.Fetch(ctx)
	}
	return dwd.Fetch(ctx)
}

func (w *Worker) getGeo(
	ctx context.Context,
	id string,
) (dwd.GeoPosition, error) {
	if w.Geo != nil {
		return w.Geo(ctx, id)
	}
	return dwd.LookupCountyPosition(ctx, id)
}

// Run continuously checks DWD warnings until cancelled.
// The configured poll interval is evaluated after every cycle.
func (w *Worker) Run(ctx context.Context) error {
	if w.LoadConfig == nil {
		return fmt.Errorf("DWD config loader missing")
	}

	logger := w.Logger
	if logger == nil {
		logger = slog.Default()
	}

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		result, err := w.Cycle(ctx)
		if err != nil {
			logger.Error("DWD worker cycle", "err", err)
		} else {
			logger.Info(
				"DWD worker cycle",
				"warnings", result.Warnings,
				"planned", result.Planned,
				"queued", result.Queued,
				"dry_run", result.DryRun,
			)
		}

		interval := 5 * time.Minute

		if cfg, err := w.LoadConfig(ctx); err == nil {
			if cfg.IntervalMin >= 5 && cfg.IntervalMin <= 60 {
				interval = cfg.PollInterval()
			}
		}

		timer := time.NewTimer(interval)

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// DefaultStatePath is suitable for the existing Graywolf service
// working directory, which is /var/lib/graywolf.
func DefaultStatePath() string {
	if value := os.Getenv("DWD_TX_STATE"); value != "" {
		return value
	}
	return "/var/lib/graywolf/dwd-tx-state.json"
}
