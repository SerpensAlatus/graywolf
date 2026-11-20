package dwd

import "testing"

func TestWeatherSymbols(t *testing.T) {
	cases := []struct {
		event string
		table byte
		code  byte
	}{
		{"WINDBÖEN", '/', '_'},
		{"SCHWERE GEWITTER", '\\', 'T'},
		{"STARKREGEN", '\\', 'I'},
		{"SCHNEEFALL", '\\', 'G'},
		{"EISREGEN", '\\', 'F'},
		{"HOCHWASSER", '\\', 'w'},
	}

	for _, tc := range cases {
		t.Run(tc.event, func(t *testing.T) {
			table, code := WeatherSymbol(tc.event)
			if table != tc.table || code != tc.code {
				t.Fatalf(
					"got %c%c, want %c%c",
					table, code, tc.table, tc.code,
				)
			}
		})
	}
}
