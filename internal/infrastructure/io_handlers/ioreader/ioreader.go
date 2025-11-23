package ioreader

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"regexp"
)

var regex = regexp.MustCompile(`^(\S+) - (\S+) \[([^\]]+)\] "(\S+) ([^"]*?) (\S+)" (\d{3}) (\d+|-) "([^"]*)" "([^"]*)"$`)

func (r *IOReader) AnalyzeFile(path string, processLine func(matches []string) error) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("file open error")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		matches := regex.FindStringSubmatch(line)
		if matches == nil {
			slog.Warn("invalid log line format", "line", line)
			continue
		}
		if err := processLine(matches); err != nil {
			slog.Warn("invalid data in line format", "line", line, "err", err)
		}
	}
	return nil
}
