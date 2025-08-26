package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseFloat(t *testing.T) {
	got, err := parseFloat("value", "123.45")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 123.45 {
		t.Fatalf("got %v, want 123.45", got)
	}

	_, err = parseFloat("value", "")
	if err == nil {
		t.Fatalf("expected error for empty string")
	}

	_, err = parseFloat("value", "nope")
	if err == nil {
		t.Fatalf("expected error for bad number")
	}
}

func TestRecordToHouse(t *testing.T) {
	rec := []string{"1", "2", "3", "4", "5", "6", "7"}
	h, err := recordToHouse(rec)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if h.Value != 1 || h.Income != 2 || h.Age != 3 || h.Rooms != 4 ||
		h.Bedrooms != 5 || h.Pop != 6 || h.HH != 7 {
		t.Fatalf("unexpected struct contents: %+v", h)
	}
}

func TestCSVToJSONL(t *testing.T) {
	tmp := t.TempDir()
	in := filepath.Join(tmp, "tiny.csv")
	out := filepath.Join(tmp, "tiny.jl")

	csv := "value,income,age,rooms,bedrooms,pop,hh\n" +
		"10,1.5,20,100,10,50,25\n" +
		"20,2.5,30,200,20,60,30\n"
	if err := os.WriteFile(in, []byte(csv), 0o644); err != nil {
		t.Fatalf("write csv: %v", err)
	}

	n, err := csvToJSONL(in, out)
	if err != nil {
		t.Fatalf("csvToJSONL: %v", err)
	}
	if n != 2 {
		t.Fatalf("wrote %d lines, want 2", n)
	}

	f, err := os.Open(out)
	if err != nil {
		t.Fatalf("open out: %v", err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	count := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			t.Fatalf("empty line at %d", count)
		}
		var h House
		if err := json.Unmarshal([]byte(line), &h); err != nil {
			t.Fatalf("json decode line %d: %v", count+1, err)
		}
		count++
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if count != 2 {
		t.Fatalf("got %d lines, want 2", count)
	}
}

