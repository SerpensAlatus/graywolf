package dwd

import "testing"

func TestDefaultConfig(t *testing.T) {
	c := DefaultConfig()

	if err := c.Validate(); err != nil {
		t.Fatalf("invalid default config: %v", err)
	}

	if c.TXMode != TXOff {
		t.Fatal("TX must be disabled by default")
	}

	if c.RegionID != UnterallgaeuID {
		t.Fatal("unexpected default region")
	}
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Config)
	}{
		{
			name: "invalid level",
			edit: func(c *Config) { c.MinLevel = 5 },
		},
		{
			name: "invalid interval",
			edit: func(c *Config) { c.IntervalMin = 1 },
		},
		{
			name: "invalid mode",
			edit: func(c *Config) { c.TXMode = "unknown" },
		},
		{
			name: "RF without channel",
			edit: func(c *Config) { c.TXMode = TXRF },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := DefaultConfig()
			tt.edit(&c)

			if err := c.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
