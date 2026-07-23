package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const maxRows = 10000

type Entry struct {
	Celsius    float64
	Fahrenheit float64
}

func CelsiusToFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

func BuildTable(from, to, step float64) ([]Entry, error) {
	if math.IsNaN(from) || math.IsNaN(to) || math.IsNaN(step) ||
		math.IsInf(from, 0) || math.IsInf(to, 0) || math.IsInf(step, 0) {
		return nil, fmt.Errorf("range values must be finite")
	}
	if step <= 0 {
		return nil, fmt.Errorf("step must be greater than zero")
	}
	if from > to {
		return nil, fmt.Errorf("from must not exceed to")
	}
	rows := int(math.Floor((to-from)/step)) + 1
	if rows > maxRows {
		return nil, fmt.Errorf("range produces more than %d rows", maxRows)
	}
	entries := make([]Entry, 0, rows)
	for i := 0; i < rows; i++ {
		c := from + float64(i)*step
		entries = append(entries, Entry{Celsius: c, Fahrenheit: CelsiusToFahrenheit(c)})
	}
	return entries, nil
}

func FormatTable(entries []Entry) string {
	var b strings.Builder
	b.WriteString("Celsius  Fahrenheit\n")
	b.WriteString("-------  ----------\n")
	for _, entry := range entries {
		b.WriteString(fmt.Sprintf("%7s  %10s\n", formatNumber(entry.Celsius), formatNumber(entry.Fahrenheit)))
	}
	return b.String()
}

func formatNumber(value float64) string {
	if math.Abs(value) < 1e-9 {
		value = 0
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}
