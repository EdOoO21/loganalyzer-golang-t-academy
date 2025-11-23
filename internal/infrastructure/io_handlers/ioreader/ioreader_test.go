package ioreader_test

import (
	"errors"
	"os"
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/io_handlers/ioreader"
)

func TestAnalyzeFile(t *testing.T) {
	content := `
127.0.0.1 - user [01/Jan/2024:12:00:00] "GET /index.html HTTP/1.1" 200 123 "-" "Chrome"
invalid log line here
192.168.0.1 - user2 [02/Jan/2024:12:00:00] "POST /api HTTP/2" 404 321 "-" "Firefox"
`

	tmp, err := os.CreateTemp("", "testlog")
	if err != nil {
		t.Fatalf("cannot create temp file: %v", err)
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	if _, err := tmp.WriteString(content); err != nil {
		t.Fatalf("write temp: %v", err)
	}

	reader := &ioreader.IOReader{}

	var called [][]string
	process := func(matches []string) error {
		called = append(called, matches)
		return nil
	}

	err = reader.AnalyzeFile(tmp.Name(), process)
	if err != nil {
		t.Fatalf("AnalyzeFile returned error: %v", err)
	}

	if len(called) != 2 { // из 3 строк 2 валидные
		t.Fatalf("expected 2 valid lines parsed, got %d", len(called))
	}

	if called[0][1] != "127.0.0.1" {
		t.Errorf("unexpected first IP: %s", called[0][1])
	}
	if called[1][1] != "192.168.0.1" {
		t.Errorf("unexpected second IP: %s", called[1][1])
	}
}

func TestAnalyzeFile_ProcessLineErrorDoesNotStop(t *testing.T) {
	content := `
127.0.0.1 - user [01/Jan/2024:12:00:00] "GET /index.html HTTP/1.1" 200 123 "-" "Chrome"
127.0.0.2 - user [01/Jan/2024:12:00:01] "GET /about HTTP/1.1" 200 44 "-" "Chrome"
`

	tmp, _ := os.CreateTemp("", "testlog2")
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	tmp.WriteString(content)

	reader := &ioreader.IOReader{}

	calls := 0
	process := func(matches []string) error {
		calls++
		if calls == 1 {
			return errors.New("dummy error")
		}
		return nil
	}

	err := reader.AnalyzeFile(tmp.Name(), process)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if calls != 2 {
		t.Fatalf("processLine must be called for both lines, got %d", calls)
	}
}

func TestAnalyzeFile_FileNotFound(t *testing.T) {
	reader := &ioreader.IOReader{}
	err := reader.AnalyzeFile("no_such_file.txt", func([]string) error { return nil })
	if err == nil {
		t.Fatalf("expected error for missing file, got nil")
	}
}
