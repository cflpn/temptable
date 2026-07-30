package main

import (
	"context"
	"flag"
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "temptable:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("temptable", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	from := fs.Float64("from", 0, "first Celsius value")
	to := fs.Float64("to", 100, "last Celsius value")
	step := fs.Float64("step", 10, "step in Celsius degrees")
	source := fs.String("source", "", "optional JSON endpoint with celsius readings")
	if err := fs.Parse(args); err != nil {
		return err
	}
	entries, err := BuildTable(*from, *to, *step)
	if err != nil {
		return err
	}
	if *source != "" {
		remote, err := fetchReadings(context.Background(), *source)
		if err != nil {
			return fmt.Errorf("fetch readings: %w", err)
		}
		entries = append(entries, remote...)
	}
	fmt.Print(FormatTable(entries))
	return nil
}
