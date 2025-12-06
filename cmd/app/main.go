package main

import (
	"errors"
	"log"
	"os"

	application "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
	ioreader "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/io_handlers/ioreader"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/io_handlers/iowriter"
	parsers "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/parsers"
)

type ErrorType = int

const (
	ErrorUnexpected ErrorType = iota + 1
	ErrorInvalidInput
)

func main() {
	p := parsers.NewParser()
	r := ioreader.NewReader()

	stats := domain.NewStats()

	config, err := p.ParseFlags(os.Args[1:])
	if err != nil {
		log.Println(err)
		os.Exit(ErrorInvalidInput)
	}

	var sw application.StatsWriter
	switch config.Format {
	case "json":
		sw = iowriter.NewJsonWriter()
	case "markdown":
		sw = iowriter.NewMDWriter()
	default:
		os.Exit(ErrorInvalidInput)
	}

	app := application.NewApp(config, stats, p, r, sw)

	err = app.Run()
	if err != nil {
		log.Println(err)
		if errors.Is(err, domain.FileOpenError) {
			os.Exit(ErrorInvalidInput)
		}
		os.Exit(ErrorUnexpected)
	}
}
