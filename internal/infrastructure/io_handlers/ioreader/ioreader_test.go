package ioreader_test

import (
	"os"
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/io_handlers/ioreader"
)

func TestReadLine_ParsesValidLines(t *testing.T) {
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

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		t.Fatalf("write temp: %v", err)
	}

	tmp.Close()

	reader := &ioreader.IOReader{}

	f, err := reader.Open(tmp.Name())
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer reader.Close(f)

	var called [][]string
	ch := reader.ReadLine(f)
	for matches := range ch {
		called = append(called, matches)
	}

	if len(called) != 2 {
		t.Fatalf("expected 2 valid lines parsed, got %d", len(called))
	}

	if called[0][1] != "127.0.0.1" {
		t.Errorf("unexpected first IP: %s", called[0][1])
	}
	if called[1][1] != "192.168.0.1" {
		t.Errorf("unexpected second IP: %s", called[1][1])
	}
}

func TestReadLine_ProcessErrorDoesNotStopReading(t *testing.T) {
	content := `
127.0.0.1 - user [01/Jan/2024:12:00:00] "GET /index.html HTTP/1.1" 200 123 "-" "Chrome"
127.0.0.2 - user [01/Jan/2024:12:00:01] "GET /about HTTP/1.1" 200 44 "-" "Chrome"
`

	tmp, err := os.CreateTemp("", "testlog2")
	if err != nil {
		t.Fatalf("cannot create temp file: %v", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		t.Fatalf("write temp: %v", err)
	}
	tmp.Close()

	reader := &ioreader.IOReader{}

	f, err := reader.Open(tmp.Name())
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer reader.Close(f)

	calls := 0
	process := func(matches []string) error {
		calls++
		if calls == 1 {
			return &testError{"dummy error"}
		}
		return nil
	}

	ch := reader.ReadLine(f)
	for matches := range ch {

		_ = process(matches)
	}

	if calls != 2 {
		t.Fatalf("process must be called for both lines, got %d", calls)
	}
}

func TestOpen_FileNotFound(t *testing.T) {
	reader := &ioreader.IOReader{}
	_, err := reader.Open("no_such_file.txt")
	if err == nil {
		t.Fatalf("expected error for missing file, got nil")
	}
}

type testError struct {
	msg string
}

func (e *testError) Error() string { return e.msg }
