package domain

import "time"

type Config struct {
	Paths          []string
	Format, Output string
	From, To       time.Time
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
