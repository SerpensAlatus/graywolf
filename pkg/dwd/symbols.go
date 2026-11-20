package dwd

import "strings"

// WeatherSymbol returns the APRS symbol table and code
// according to the DWD event.
func WeatherSymbol(event string) (byte, byte) {
	e := strings.ToUpper(event)

	switch {
	case containsAny(e,
		"HOCHWASSER", "ÜBERFLUTUNG",
		"UEBERFLUTUNG", "ÜBERSCHWEMMUNG"):
		return '\\', 'w'

	case containsAny(e,
		"GEWITTER", "BLITZSCHLAG"):
		return '\\', 'T'

	case containsAny(e,
		"EISREGEN", "GEFRIERENDER REGEN"):
		return '\\', 'F'

	case containsAny(e,
		"SCHNEE", "SCHNEEFALL", "SCHNEESCHAUER"):
		return '\\', 'G'

	case containsAny(e,
		"REGEN", "STARKREGEN",
		"DAUERREGEN", "REGENSCHAUER"):
		return '\\', 'I'

	default:
		// General weather symbol.
		// Includes wind, storm and unknown events.
		return '/', '_'
	}
}

func containsAny(s string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(s, term) {
			return true
		}
	}
	return false
}
