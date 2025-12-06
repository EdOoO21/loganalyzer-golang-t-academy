package parsers

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/pflag"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
)

func (c *Parser) ParseFlags(args []string) (*domain.Config, error) {
	fs := pflag.NewFlagSet("inputParams", pflag.ExitOnError)
	paths := fs.StringArrayP("path", "p", []string{}, "paths of log files")
	format := fs.StringP("format", "f", "", "format type")
	output := fs.StringP("output", "o", "", "output path")
	from := fs.String("from", "", "from time")
	to := fs.String("to", "", "to time")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	// разделил на валидаторы для тестов + чтобы видеть, что точно корректно
	pathsParsed, err := validateAndGetPaths(*paths)
	if err != nil {
		return nil, err
	} // все провалидировать потом пофайлово

	if err := validateFormat(*format); err != nil {
		return nil, err
	} // все провалидировано

	if err := validateOutput(*format, *output); err != nil {
		return nil, err
	} // провалидировать при открытии, тк между этой валидацией и реальным
	// открытием может что угодно случится с файлом

	fromTime, err := c.ParseTime(*from)
	if err != nil {
		return nil, err
	}

	toTime, err := c.ParseTime(*to)
	if err != nil {
		return nil, err
	}

	if err := validateTime(fromTime, toTime); err != nil {
		return nil, err
	}

	config := domain.NewConfig(pathsParsed, *format, *output, *fromTime, *toTime)

	return config, nil
}

func (c *Parser) ParseTime(t string) (*time.Time, error) {
	layouts := []string{
		"2006-01-02",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05-07:00",
		"02/Jan/2006:15:04:05 -0700",
	}
	var res time.Time
	for _, layout := range layouts {
		if res.IsZero() {
			res, _ = time.Parse(layout, t)
		}
	}
	if res.IsZero() && (t != "") {
		return nil,
			fmt.Errorf("failed to parse time, supported formats: \n\t%s\n\t%s\n\t%s\n\t%s",
				layouts[0], layouts[1], layouts[2], layouts[3])
	}

	return &res, nil
}

func (c *Parser) ParseInt(s string) (int, error) {
	switch s {
	case "-":
		return 0, nil
	default:
		val, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			return 0, err
		}
		return val, nil
	}
}

func (p *Parser) ParseLogData(matches []string, from, to time.Time) (*domain.LogData, error) {
	timeLocal, err := p.ParseTime(matches[3])
	if err != nil {
		return nil, err
	}

	statusCode, err := p.ParseInt(matches[7])
	if err != nil {
		return nil, err
	}

	bodyBytesSend, err := p.ParseInt(matches[8])
	if err != nil {
		return nil, err
	}

	if !((timeLocal.After(from) || from.IsZero()) &&
		(timeLocal.Before(to) || to.IsZero())) {
		return nil, nil
	}

	return domain.NewLogData(matches, *timeLocal, statusCode, bodyBytesSend), nil
}
