package iowriter_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/io_handlers/iowriter"
)

func TestWriteStats_JSON(t *testing.T) {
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

	w := &iowriter.IOWriter{}
	err = w.WriteStats(stats, "json", tmp.Name())
	if err != nil {
		t.Fatalf("WriteStats returned error: %v", err)
	}

	data, err := os.ReadFile(tmp.Name())
	if err != nil {
		t.Fatalf("cannot read output: %v", err)
	}

	var output map[string]any
	if err := json.Unmarshal(data, &output); err != nil {
		t.Fatalf("invalid JSON written: %v", err)
	}

	// проверяем что ключи есть
	if output["totalRequestsCount"] != float64(2) {
		t.Errorf("expected totalRequestsCount=2, got %v", output["totalRequestsCount"])
	}
}

func TestWriteStats_Markdown(t *testing.T) {
	tmp, _ := os.CreateTemp("", "out.md")
	defer os.Remove(tmp.Name())
	tmp.Close()

	stats := &domain.Stats{
		TotalRequests:     10,
		TotalSizeResponse: 1000,
		MaxSizeResponse:   300,
	}

	w := &iowriter.IOWriter{}
	err := w.WriteStats(stats, "markdown", tmp.Name())
	if err != nil {
		t.Fatalf("WriteStats returned error: %v", err)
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

func TestWriteStats_InvalidFormat(t *testing.T) {
	w := &iowriter.IOWriter{}
	err := w.WriteStats(&domain.Stats{}, "xml", "out")
	if err == nil {
		t.Fatal("expected error for invalid format, got nil")
	}
}
