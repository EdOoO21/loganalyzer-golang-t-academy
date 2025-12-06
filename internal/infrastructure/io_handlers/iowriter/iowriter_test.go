package iowriter_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/io_handlers/iowriter"
)

func TestJsonWriter_Write(t *testing.T) {
	tmp, err := os.CreateTemp("", "out.json")
	if err != nil {
		t.Fatalf("cannot create temp: %v", err)
	}

	defer os.Remove(tmp.Name())
	tmp.Close()

	stats := &domain.Stats{
		TotalRequests:     2,
		TotalSizeResponse: 300,
		MaxSizeResponse:   200,
		ResourceRates: map[string]int{
			"/home": 1,
			"/api":  1,
		},
		CodeResponses: map[int]int{
			200: 2,
		},
		DayDistribution: map[string]*domain.DateStat{
			"2024-01-01": {Weekday: "Monday", Count: 2},
		},
	}

	w := &iowriter.JsonWriter{}
	if err := w.Write(stats, tmp.Name()); err != nil {
		t.Fatalf("JsonWriter.Write returned error: %v", err)
	}

	data, err := os.ReadFile(tmp.Name())
	if err != nil {
		t.Fatalf("cannot read output: %v", err)
	}

	var output map[string]any
	if err := json.Unmarshal(data, &output); err != nil {
		t.Fatalf("invalid JSON written: %v", err)
	}

	if output["totalRequestsCount"] != float64(2) {
		t.Errorf("expected totalRequestsCount=2, got %v", output["totalRequestsCount"])
	}
}

func TestMDWriter_Write(t *testing.T) {
	tmp, err := os.CreateTemp("", "out.md")
	if err != nil {
		t.Fatalf("cannot create temp: %v", err)
	}
	defer os.Remove(tmp.Name())
	tmp.Close()

	stats := &domain.Stats{
		TotalRequests:     10,
		TotalSizeResponse: 1000,
		MaxSizeResponse:   300,
	}

	w := &iowriter.MDWriter{}
	if err := w.Write(stats, tmp.Name()); err != nil {
		t.Fatalf("MDWriter.Write returned error: %v", err)
	}

	content, err := os.ReadFile(tmp.Name())
	if err != nil {
		t.Fatalf("cannot read markdown file: %v", err)
	}

	str := string(content)
	if !strings.Contains(str, "Total: 10 requests") {
		t.Errorf("markdown missing total requests: %s", str)
	}
}
