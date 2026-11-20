package dwd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	WarningsURL    = "https://www.dwd.de/DWD/warnungen/warnapp/json/warnings.json"
	UnterallgaeuID = "109778000"
)

type Alert struct {
	RegionName  string `json:"regionName"`
	Event       string `json:"event"`
	Headline    string `json:"headline"`
	Description string `json:"description"`
	Level       int    `json:"level"`
	Start       int64  `json:"start"`
	End         int64  `json:"end"`
}

func (a Alert) StartTime() time.Time {
	return time.UnixMilli(a.Start)
}

func (a Alert) EndTime() time.Time {
	return time.UnixMilli(a.End)
}

type Feed struct {
	Time     int64              `json:"time"`
	Warnings map[string][]Alert `json:"warnings"`
}

func ParseWarnings(raw []byte) (*Feed, error) {
	s := strings.TrimSpace(string(raw))

	const prefix = "warnWetter.loadWarnings("
	if strings.HasPrefix(s, prefix) {
		s = strings.TrimPrefix(s, prefix)
		s = strings.TrimSuffix(s, ";")
		if !strings.HasSuffix(s, ")") {
			return nil, fmt.Errorf("invalid JSONP wrapper")
		}
		s = strings.TrimSuffix(s, ")")
	}

	var feed Feed
	if err := json.Unmarshal([]byte(s), &feed); err != nil {
		return nil, fmt.Errorf("decode DWD: %w", err)
	}

	if feed.Warnings == nil {
		return nil, fmt.Errorf("DWD warnings field missing")
	}

	return &feed, nil
}

func Fetch(ctx context.Context) (*Feed, error) {
	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, WarningsURL, nil,
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Graywolf-DWD/0.1")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("DWD request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("DWD HTTP %d", resp.StatusCode)
	}

	// Limit incoming data to 2 MiB.
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > 2*1024*1024 {
		return nil, fmt.Errorf("DWD response too large")
	}

	return ParseWarnings(raw)
}

func (f *Feed) RegionWarnings(regionID string) []Alert {
	return f.Warnings[regionID]
}
