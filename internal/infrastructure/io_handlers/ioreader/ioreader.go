package ioreader

import (
	"bufio"
	"log/slog"
	"os"
	"regexp"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
)

var (
	regex = regexp.MustCompile(`^(\S+) - (\S+) \[([^\]]+)\] "(\S+) ([^"]*?) (\S+)" (\d{3}) (\d+|-) "([^"]*)" "([^"]*)"$`)
)

const (
	AmountOfParameters int = 11
)

func (r *IOReader) ReadLine(file *os.File) <-chan []string {

	ch := make(chan []string)
	go func() {
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {

			line := scanner.Text()
			matches := regex.FindStringSubmatch(line)
			if matches == nil {
				slog.Warn("invalid log line format", "line", line)
				continue
			}
			if len(matches) != AmountOfParameters {
				slog.Warn("error to parse string")
				continue
			}
			ch <- matches
		}
		if err := scanner.Err(); err != nil {
			slog.Warn("scanner error", "err", err)
		}
		close(ch)
	}()
	return ch
}

func (r *IOReader) Open(path string) (*os.File, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, domain.FileOpenError
	}
	return file, nil
}

func (r *IOReader) Close(file *os.File) {
	file.Close()
}
