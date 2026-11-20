package main

import (
	"context"
	"fmt"
	"log"

	"github.com/chrissnell/graywolf/pkg/dwd"
)

func main() {
	const stateFile = "dwd-state.json"

	feed, err := dwd.Fetch(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	state, err := dwd.LoadState(stateFile)
	if err != nil {
		log.Fatal(err)
	}

	alerts := feed.RegionWarnings(dwd.UnterallgaeuID)
	changes := state.Compare(dwd.UnterallgaeuID, alerts)

	fmt.Println("=== Graywolf DWD Monitor ===")
	fmt.Println("Aktive Warnungen:", len(alerts))
	fmt.Println("Neue:", len(changes.New))
	fmt.Println("Aktualisierte:", len(changes.Updated))
	fmt.Println("Verschwundene:", len(changes.Missing))

	for _, key := range changes.New {
		fmt.Println("NEU:", key)
	}
	for _, key := range changes.Updated {
		fmt.Println("UPDATE:", key)
	}
	for _, key := range changes.Missing {
		fmt.Println("NICHT MEHR VORHANDEN:", key)
	}

	if err := state.Save(stateFile); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Status gespeichert.")
	fmt.Println("TESTMODUS - KEIN TX")
}
