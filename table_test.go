package main

import (
	"context"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	cases := []struct {
		celsius    float64
		fahrenheit float64
	}{
		{0, 32},
		{100, 212},
		{-40, -40},
		{37, 98.6},
	}
	for _, tc := range cases {
		got := CelsiusToFahrenheit(tc.celsius)
		if math.Abs(got-tc.fahrenheit) > 1e-9 {
			t.Fatalf("CelsiusToFahrenheit(%v) = %v, want %v", tc.celsius, got, tc.fahrenheit)
		}
	}
}

func TestBuildTable(t *testing.T) {
	entries, err := BuildTable(0, 20, 10)
	if err != nil {
		t.Fatalf("BuildTable returned error: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("got %d rows, want 3", len(entries))
	}
	if entries[1].Celsius != 10 || entries[1].Fahrenheit != 50 {
		t.Fatalf("unexpected middle row: %+v", entries[1])
	}
}

func TestBuildTableValidation(t *testing.T) {
	if _, err := BuildTable(0, 10, 0); err == nil || !strings.Contains(err.Error(), "step must be greater than zero") {
		t.Fatalf("zero step error = %v", err)
	}
	if _, err := BuildTable(10, 0, 1); err == nil || !strings.Contains(err.Error(), "from must not exceed to") {
		t.Fatalf("reversed range error = %v", err)
	}
	if _, err := BuildTable(0, 20000, 1); err == nil || !strings.Contains(err.Error(), "more than 10000 rows") {
		t.Fatalf("row limit error = %v", err)
	}
}

func TestFormatTable(t *testing.T) {
	out := FormatTable([]Entry{{Celsius: 0, Fahrenheit: 32}})
	for _, want := range []string{"Celsius", "Fahrenheit", "32"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q: %s", want, out)
		}
	}
}

func TestFetchReadings(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"readings":[{"celsius":21.5},{"celsius":-4}]}`)
	}))
	defer server.Close()

	entries, err := fetchReadings(context.Background(), server.URL)
	if err != nil {
		t.Fatalf("fetchReadings returned error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d readings, want 2", len(entries))
	}
	if math.Abs(entries[0].Fahrenheit-70.7) > 1e-9 {
		t.Fatalf("first Fahrenheit = %v, want 70.7", entries[0].Fahrenheit)
	}
}

func TestFetchReadingsStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusBadGateway)
	}))
	defer server.Close()

	if _, err := fetchReadings(context.Background(), server.URL); err == nil {
		t.Fatal("expected an error for a non-200 response")
	}
}
