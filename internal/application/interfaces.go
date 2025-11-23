package application

import (
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
)

type Parser interface {
	ParseInt(s string) (int, error)
	ParseTime(t string) (*time.Time, error)
}

type Reader interface {
	AnalyzeFile(path string, processLine func(matches []string) error) error
}

type Writer interface {
	WriteStats(stats *domain.Stats, format, output string) error
}
