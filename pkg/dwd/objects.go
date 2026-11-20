package dwd

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/chrissnell/graywolf/pkg/beacon"
)

// ObjectName generates a stable 9-character APRS object name.
func ObjectName(regionID string, a Alert) string {
	key := AlertKey(regionID, a)
	hash := sha256.Sum256([]byte(key))
	return fmt.Sprintf("D%08X", hash[:4])
}

// aprsText converts German warning text into ASCII.
func aprsText(s string) string {
	replacer := strings.NewReplacer(
		"Ä", "AE", "Ö", "OE", "Ü", "UE",
		"ä", "ae", "ö", "oe", "ü", "ue",
		"ß", "SS",
	)

	s = strings.ToUpper(replacer.Replace(s))

	var b strings.Builder
	for _, r := range s {
		if r >= 32 && r <= 126 {
			b.WriteRune(r)
		}
	}

	return b.String()
}

// ObjectPacket builds an APRS information field.
// live=false generates an APRS kill object.
// This function does not transmit.
func ObjectPacket(
	regionID string,
	a Alert,
	live bool,
	lat, lon float64,
	now time.Time,
) string {

	name := ObjectName(regionID, a)

	// Select the weather symbol dynamically.
	symbolTable, symbolCode := WeatherSymbol(a.Event)

	status := "ACTIVE"
	if !live {
		status = "ENDED"
	}

	event := aprsText(a.Event)
	if len(event) > 25 {
		event = event[:25]
	}

	comment := fmt.Sprintf(
		"DWD L%d %s %s",
		a.Level,
		event,
		status,
	)

	return beacon.ObjectInfo(
		name,
		live,
		beacon.DHMZulu(now.UTC()),
		lat,
		lon,
		0,
		symbolTable,
		symbolCode,
		"",
		comment,
	)
}
