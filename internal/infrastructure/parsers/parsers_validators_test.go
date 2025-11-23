package parsers

import (
	"fmt"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
)

func TestParseValidateFlags(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected *domain.Config
		err      error
	}{
		{
			name: "no_arguments_got",
			args: []string{},
			expected: domain.NewConfig(
				[]string{},
				"",
				"",
				time.Time{},
				time.Time{},
			),
			err: fmt.Errorf("no files got to analyze"),
		},
		{
			name: "invalid_format",
			args: []string{
				"-p", getCurrentTestPath("a.log"),
				"-f", "xml",
			},
			expected: domain.NewConfig(
				[]string{getCurrentTestPath("a.log")},
				"xml",
				"",
				time.Time{},
				time.Time{},
			),
			err: fmt.Errorf("incorrect output format: %s, have to be json or markdown", "xml"),
		},
		{
			name: "empty_format",
			args: []string{
				"-p", getCurrentTestPath("a.log"),
				"-o", "out.md",
			},
			expected: domain.NewConfig(
				[]string{getCurrentTestPath("a.log")},
				"",
				"out.md",
				time.Time{},
				time.Time{},
			),
			err: fmt.Errorf("incorrect output format: , have to be json or markdown"),
		},
		{
			name: "empty_output",
			args: []string{
				"--path", getCurrentTestPath("a.txt"),
				"--format", "markdown",
			},
			expected: domain.NewConfig(
				[]string{getCurrentTestPath("a.txt")},
				"markdown",
				"",
				time.Time{},
				time.Time{},
			),
			err: fmt.Errorf("mismatch types of output path and format:  and markdown"),
		},
		{
			name: "mismatch_output_and_format",
			args: []string{
				"-p", getCurrentTestPath("a.log"),
				"-f", "json",
				"-o", "out.md",
			},
			expected: domain.NewConfig(
				[]string{getCurrentTestPath("a.log")},
				"json",
				"out.md",
				time.Time{},
				time.Time{},
			),
			err: fmt.Errorf("mismatch types of output path and format: %s and %s", "out.md", "json"),
		},
		{
			name: "invalid_time_parse",
			args: []string{
				"-p", getCurrentTestPath("a.log"),
				"--format", "json",
				"--output", "out.json",
				"--from", "not-a-time",
				"--to", "also-not-time",
			},
			expected: domain.NewConfig(
				[]string{getCurrentTestPath("a.log")},
				"json",
				"out.json",
				time.Time{},
				time.Time{},
			),
			err: fmt.Errorf(
				"failed to parse time, supported formats: \n\t%s\n\t%s\n\t%s\n\t%s",
				"2006-01-02",
				"2006-01-02T15:04:05",
				"2006-01-02T15:04:05Z",
				"2006-01-02T15:04:05-07:00",
			),
		},
		{
			name: "fromTime_bigger_than_toTime",
			args: []string{
				"-p", getCurrentTestPath("app.log"),
				"-f", "json",
				"-o", "out.json",
				"--from", "2025-01-01",
				"--to", "2020-01-02T03:04:05",
			},
			expected: domain.NewConfig(
				[]string{"app.log"},
				"json",
				"out.json",
				time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
				time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC),
			),
			err: fmt.Errorf("from time is >= to time"),
		},
		{
			name: "ok_single_path_json_short_flags",
			args: []string{
				"-p", getCurrentTestPath("app.log"),
				"-f", "json",
				"-o", "out.json",
				"--from", "2020-01-01",
				"--to", "2020-01-02T03:04:05",
			},
			expected: domain.NewConfig(
				[]string{getCurrentTestPath("app.log")},
				"json",
				"out.json",
				time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
				time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC),
			),
			err: nil,
		},
		{
			name: "ok_single_path_markdown_long_flags",
			args: []string{
				"--path", getCurrentTestPath("logs.txt"),
				"-f", "markdown",
				"-o", "out.md",
				"--from", "2025-12-10",
				"--to", "2025-12-11T07:01:02",
			},
			expected: domain.NewConfig(
				[]string{getCurrentTestPath("logs.txt")},
				"markdown",
				"out.md",
				time.Date(2025, 12, 10, 0, 0, 0, 0, time.UTC),
				time.Date(2025, 12, 11, 7, 1, 2, 0, time.UTC),
			),
			err: nil,
		},
		{
			name: "ok_multiple_paths_markdown",
			args: []string{
				"-p", getCurrentTestPath("a.log"),
				"-p", getCurrentTestPath("b.txt"),
				"--path", getCurrentTestPath("c.log"),
				"-f", "markdown",
				"-o", "out.md",
				"--from", "2021-12-31T23:59:59Z",
				"--to", "2022-01-01T00:00:00Z",
			},
			expected: domain.NewConfig(
				[]string{getCurrentTestPath("a.log"),
					getCurrentTestPath("b.txt"),
					getCurrentTestPath("c.log")},
				"markdown",
				"out.md",
				time.Date(2021, 12, 31, 23, 59, 59, 0, time.UTC),
				time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
			),
			err: nil,
		},
		{
			name: "ok_regex",
			args: []string{
				"-p", getCurrentTestPath("a*.log"),
				"-p", getCurrentTestPath("b*.txt"),
				"--path", getCurrentTestPath("c*"),
				"-f", "markdown",
				"-o", "out.md",
				"--from", "2021-12-31T23:59:59Z",
				"--to", "2022-01-01T00:00:00Z",
			},
			expected: domain.NewConfig(
				[]string{getCurrentTestPath("a.log"),
					getCurrentTestPath("app.log"),
					getCurrentTestPath("b.txt"),
					getCurrentTestPath("back.txt"),
					getCurrentTestPath("c.log"),
					getCurrentTestPath("case.txt"),
					getCurrentTestPath("ccc.log")},
				"markdown",
				"out.md",
				time.Date(2021, 12, 31, 23, 59, 59, 0, time.UTC),
				time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
			),
			err: nil,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			cli := Parser{}
			c, err := cli.ParseFlags(tc.args)
			if tc.err != nil {
				if err == nil {
					t.Fatalf("%s: expected error %q, got nil", tc.name, tc.err.Error())
				}
				if err.Error() != tc.err.Error() {
					t.Fatalf("expected %q, got %q", tc.err.Error(), err.Error())
				} else {
					return
				}
			} else {
				if err != nil {
					t.Fatalf("%s: expected no error, got %v", tc.name, err)
				}
			}

			if c.Format != tc.expected.Format {
				t.Fatalf("expected Format: %s, got: %s", tc.expected.Format, c.Format)
			}
			if c.Output != tc.expected.Output {
				t.Fatalf("expected Output: %s, got: %s", tc.expected.Output, c.Output)
			}
			if !reflect.DeepEqual(tc.expected.Paths, c.Paths) {
				t.Fatalf("expected Paths: %v, got: %v", tc.expected.Paths, c.Paths)
			}
			if !c.From.Equal(tc.expected.From) {
				t.Fatalf("from mismatch: got %v, expected %v", c.From, tc.expected.From)
			}

			if !c.To.Equal(tc.expected.To) {
				t.Fatalf("to mismatch: got %v, expected %v", c.To, tc.expected.To)
			}

		})
	}
}

func getCurrentTestPath(path string) string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filename, "..", "..", "..", "..", "testcases", path)
}

func TestParseInt(t *testing.T) {
	tests := []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"-", 0, false},
		{"", 0, true},
		{"0", 0, false},
		{" 0 ", 0, false},
		{"-0", 0, false},
		{"+5", 5, false},
		{" +42 ", 42, false},
		{"007", 7, false},
		{"123", 123, false},
		{"-123", -123, false},
		{"1 2", 0, true},
		{"abc", 0, true},
		{"\n", 0, true},
		{"\t42", 42, false},
		{" - ", 0, true},
		{"–", 0, true},
		{"٠", 0, true},
		{"999999999999999999999999", 0, true},
		{"+-5", 0, true},
		{"2147483647", 2147483647, false},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("case-%02d-%q", i+1, tc.in), func(t *testing.T) {
			var p Parser
			got, err := p.ParseInt(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseInt(%q) expected error, got nil and value %d", tc.in, got)
				}
			} else {
				if err != nil {
					t.Fatalf("parseInt(%q) unexpected error: %v", tc.in, err)
				}
				if got != tc.want {
					t.Fatalf("parseInt(%q) = %d, want %d", tc.in, got, tc.want)
				}
			}
		})
	}
}
