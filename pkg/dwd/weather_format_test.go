package dwd

import (
    "fmt"
    "strings"
    "testing"
    "time"
)

func TestWeatherFormatPreview(t *testing.T) {
    now := time.Now().UTC()

    examples := []Alert{
        {
            Event: "LEICHTER SCHNEEFALL",
            Description: "Es tritt im Warnzeitraum leichter Schneefall mit Mengen bis 5 cm auf.",
            Level: 2,
            End: now.Add(6 * time.Hour).UnixMilli(),
        },
        {
            Event: "GLÄTTE",
            Description: "Es besteht Glättegefahr.",
            Level: 2,
            End: now.Add(4 * time.Hour).UnixMilli(),
        },
        {
            Event: "FROST",
            Description: "Es tritt leichter Frost zwischen -2 und -5 Grad auf.",
            Level: 2,
            End: now.Add(8 * time.Hour).UnixMilli(),
        },
    }

    for _, a := range examples {
        packet := ObjectPacket(
            "109778000", a, true,
            48.0503, 10.4165, now,
        )

        fmt.Println("\nWARNUNG:", a.Event)
        fmt.Println("APRS:", packet)

        if !strings.Contains(packet, "DWD L2") {
            t.Errorf("Warnstufe fehlt: %s", packet)
        }
    }
}
