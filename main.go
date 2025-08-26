package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func printUsage() {
	fmt.Println("csv2jsonl - convert CSV to JSON Lines")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  csv2jsonl <input.csv> <output.jl>")
	fmt.Println()
	fmt.Println("Example:")
	fmt.Println("  csv2jsonl housesInput.csv housesOutput.jl")
}

func validateInput(in string) error {
	info, err := os.Stat(in)
	if err != nil {
		return fmt.Errorf("cannot stat input file: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("input path is a directory, not a file: %s", in)
	}
	return nil
}

func ensureOutputDir(out string) error {
	dir := filepath.Dir(out)
	if dir == "." || dir == "" {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}

type House struct {
	Value    float64 `json:"value"`
	Income   float64 `json:"income"`
	Age      float64 `json:"age"`
	Rooms    float64 `json:"rooms"`
	Bedrooms float64 `json:"bedrooms"`
	Pop      float64 `json:"pop"`
	HH       float64 `json:"hh"`
}

func parseFloat(name, s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty value for %s", name)
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s=%q: %w", name, s, err)
	}
	return f, nil
}

func recordToHouse(rec []string) (House, error) {
	if len(rec) < 7 {
		return House{}, fmt.Errorf("expected 7 fields, got %d", len(rec))
	}
	v, err := parseFloat("value", rec[0])
	if err != nil {
		return House{}, err
	}
	inc, err := parseFloat("income", rec[1])
	if err != nil {
		return House{}, err
	}
	a, err := parseFloat("age", rec[2])
	if err != nil {
		return House{}, err
	}
	r, err := parseFloat("rooms", rec[3])
	if err != nil {
		return House{}, err
	}
	b, err := parseFloat("bedrooms", rec[4])
	if err != nil {
		return House{}, err
	}
	p, err := parseFloat("pop", rec[5])
	if err != nil {
		return House{}, err
	}
	hh, err := parseFloat("hh", rec[6])
	if err != nil {
		return House{}, err
	}

	return House{
		Value: v, Income: inc, Age: a, Rooms: r,
		Bedrooms: b, Pop: p, HH: hh,
	}, nil
}

func csvToJSONL(inPath, outPath string) (int, error) {
	inF, err := os.Open(inPath)
	if err != nil {
		return 0, err
	}
	defer inF.Close()

	outF, err := os.Create(outPath)
	if err != nil {
		return 0, err
	}
	defer outF.Close()

	r := csv.NewReader(inF)

	// Skip header row: value,income,age,rooms,bedrooms,pop,hh
	if _, err := r.Read(); err != nil {
		return 0, fmt.Errorf("read header: %w", err)
	}

	w := bufio.NewWriter(outF)
	defer w.Flush()
	enc := json.NewEncoder(w)

	count := 0
	for {
		rec, err := r.Read()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return count, fmt.Errorf("read record %d: %w", count+1, err)
		}
		h, err := recordToHouse(rec)
		if err != nil {
			return count, fmt.Errorf("row %d: %w", count+1, err)
		}
		if err := enc.Encode(h); err != nil {
			return count, fmt.Errorf("encode row %d: %w", count+1, err)
		}
		count++
	}
	return count, nil
}

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "-h" || os.Args[1] == "--help") {
		printUsage()
		return
	}
	if len(os.Args) != 3 {
		printUsage()
		os.Exit(1)
	}

	inPath := os.Args[1]
	outPath := os.Args[2]

	if err := validateInput(inPath); err != nil {
		log.Fatalf("input error: %v", err)
	}
	if err := ensureOutputDir(outPath); err != nil {
		log.Fatalf("output path error: %v", err)
	}

	lines, err := csvToJSONL(inPath, outPath)
	if err != nil {
		log.Fatalf("conversion error: %v", err)
	}
	fmt.Printf("Wrote %d JSON lines to %s\n", lines, outPath)
}
