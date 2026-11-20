package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/chrissnell/graywolf/pkg/dwd"
)

func main() {
	fmt.Println("=== Graywolf DWD Weather Alerts ===")
	fmt.Println("Region: Landkreis Unterallgaeu")
	fmt.Println("DWD-ID:", dwd.UnterallgaeuID)
	fmt.Println()

	feed, err := dwd.Fetch(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, "DWD Fehler:", err)
		os.Exit(1)
	}

	alerts := feed.RegionWarnings(dwd.UnterallgaeuID)
	now := time.Now()

	fmt.Printf("DWD-Warnungen: %d\n", len(alerts))

	if len(alerts) == 0 {
		fmt.Println("Keine aktuellen Warnungen vorhanden.")
		return
	}

	for i, a := range alerts {
		fmt.Printf("\n--- Warnung %d ---\n", i+1)
		fmt.Println("Region:", a.RegionName)
		fmt.Println("Ereignis:", a.Event)
		fmt.Println("Warnstufe:", a.Level)
		fmt.Println("Beginn:", a.StartTime().Local().Format("02.01.2006 15:04"))
		fmt.Println("Ende:", a.EndTime().Local().Format("02.01.2006 15:04"))
		fmt.Println("Beschreibung:", a.Description)

		if a.EndTime().Before(now) {
			fmt.Println("Status: abgelaufen")
			continue
		}

		warning := dwd.Warning{
			Event:   a.Event,
			Level:   a.Level,
			Expires: a.EndTime(),
		}

		packet := dwd.BuildObject(
			warning, 48.05, 10.48, now,
		)

		fmt.Println("APRS-Vorschau:")
		fmt.Println(packet)
	}

	fmt.Println("\nTESTMODUS - KEINE FUNKAUSSENDUNG")
}
