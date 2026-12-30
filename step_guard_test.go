package main

import (
	"strings"
	"testing"
)

func TestBuildTableRejectsNonPositiveStep(t *testing.T) {
	for _, step := range []float64{0, -5} {
		_, err := BuildTable(0, 10, step)
		if err == nil || !strings.Contains(err.Error(), "step must be greater than zero") {
			t.Fatalf("step %v error = %v", step, err)
		}
	}
}
