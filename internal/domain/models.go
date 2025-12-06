package domain

import (
	"errors"
	"time"
)

var (
	FileOpenError = errors.New("file open error")
)

type Config struct {
	Paths          []string
	Format, Output string
	From, To       time.Time
}

type LogData struct {
	addrRemote    string
	userRemote    string
	timeLocal     time.Time
	methodHTTP    string
	resoursePath  string
	protocol      string
	statusCode    int
	bodyBytesSend int
	refererHTTP   string
	userAgentHTTP string
}

type Stats struct {
	TotalRequests int // общее кол-во запросов

	MaxSizeResponse   int // считаем в моменте
	TotalSizeResponse int // чтобы узнать avg делим это на len(SizeResponses)

	SizeResponses []int // для персентиля 95

	CodeResponses map[int]int // для кодов ответа

	ResourceRates map[string]int // для частоты запросов

	// по мере реализации

	DayDistribution map[string]*DateStat

	Protocols map[string]struct{}
}

type DateStat struct {
	Count   int
	Weekday string
}

type RequestsPerDate struct {
	Date                    string  `json:"date"`
	Weekday                 string  `json:"weekday"`
	TotalRequestsCount      int     `json:"totalRequestsCount"`
	TotalRequestsPercentage float64 `json:"totalRequestsPercentage"`
}

type ResourseRates struct {
	Resource           string `json:"resource"`
	TotalRequestsCount int    `json:"totalRequestsCount"`
}
