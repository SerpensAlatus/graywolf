package dwd

import (
	"crypto/sha256"
	"fmt"
	"regexp"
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
		"ä", "AE", "ö", "OE", "ü", "UE",
		"ß", "SS", "ẞ", "SS",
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

	// APRS warning triangle in the alternate symbol table.
	symbolTable, symbolCode := byte('\\'), byte('!')

	// Use UTC for the on-air expiry timestamp.
	expires := a.EndTime().UTC().Format("02.01 15:04Z")
	event := strings.Join(strings.Fields(aprsText(a.Event)), " ")
	description := strings.Join(strings.Fields(aprsText(a.Description)), " ")

	if event == "" {
		event = "WETTERWARNUNG"
	}
	if len(event) > 22 {
		event = event[:22]
	}

	status := "DWD"
	if !live {
		status = "DWD ENDE"
	}

	comment := fmt.Sprintf(
		"%s L%d %s ENDE %s",
		status, a.Level, event, expires,
	)

	if live {
		// Prefer measurable weather details from the DWD text.
		// Prefer complete temperature ranges.
		rangeRE := regexp.MustCompile(
			`-?\d+(?:[.,]\d+)?\s+(?:BIS|UND)\s+-?\d+(?:[.,]\d+)?\s*(?:GRAD|C)\b`,
		)

		// Otherwise find quantitative weather details.
		valueRE := regexp.MustCompile(
			`(?:BIS\s+)?-?\d+(?:[.,]\d+)?\s*(?:CM|MM|KM/H|M/S|GRAD|L/M2)\b`,
		)

		detail := rangeRE.FindString(description)
		if detail == "" {
			detail = valueRE.FindString(description)
		}

		// Include a short, complete description only if
		// no quantitative detail was found.
		if detail == "" {
			sentence := strings.SplitN(description, ".", 2)[0]
			if len(sentence) > 0 && len(sentence) <= 30 {
				detail = sentence
			}
		}

		remaining := 75 - len(comment) - 1
		if remaining > 0 && len(detail) <= remaining {
			if detail != "" {
				comment += " " + detail
			}
		}
	}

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
