package dwd

import (
	"fmt"
	"strings"
	"time"

	"github.com/chrissnell/graywolf/pkg/beacon"
)

// Warning represents a simplified DWD warning.
type Warning struct {
	Event   string
	Level   int
	Expires time.Time
}

// BuildObject creates an APRS information field.
// It does not transmit anything.
func BuildObject(w Warning, lat, lon float64, now time.Time) string {
	event := strings.ToUpper(w.Event)

	// APRS comments on RF should remain short and ASCII-only.
	var clean strings.Builder
	for _, r := range event {
		if r >= 32 && r <= 126 {
			clean.WriteRune(r)
		}
	}

	event = clean.String()
	if len(event) > 25 {
		event = event[:25]
	}

	comment := fmt.Sprintf(
		"DWD L%d %s BIS %s",
		w.Level,
		event,
		w.Expires.UTC().Format("02Jan 15:04Z"),
	)

	return beacon.ObjectInfo(
		"DWD-UALL",
		true,
		beacon.DHMZulu(now.UTC()),
		lat,
		lon,
		0,
		'/',
		'_',
		"",
		comment,
	)
}
