package application

import (
	"os"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
)

type Parser interface {
	ParseInt(s string) (int, error)
	ParseTime(t string) (*time.Time, error)
	ParseLogData(matches []string, from, to time.Time) (*domain.LogData, error)
}

type FileAnalyzer interface {
	ReadLine(file *os.File) <-chan []string
	Open(path string) (*os.File, error)
	Close(file *os.File)
}

type StatsWriter interface {
	Write(stats *domain.Stats, output string) error
}
