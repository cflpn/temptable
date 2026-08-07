package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type readingPayload struct {
	Readings []struct {
		Celsius float64 `json:"celsius"`
	} `json:"readings"`
}

func fetchReadings(ctx context.Context, url string) ([]Entry, error) {
	if strings.TrimSpace(url) == "" {
		return nil, fmt.Errorf("source URL must not be empty")
	}
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", resp.Status)
	}
	var payload readingPayload
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode payload: %w", err)
	}
	entries := make([]Entry, 0, len(payload.Readings))
	for _, reading := range payload.Readings {
		entries = append(entries, Entry{
			Celsius:    reading.Celsius,
			Fahrenheit: CelsiusToFahrenheit(reading.Celsius),
		})
	}
	return entries, nil
}
