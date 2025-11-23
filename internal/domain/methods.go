package domain

import (
	"fmt"
	"math"
	"sort"
	"time"
)

func NewConfig(paths []string, format, output string, from, to time.Time) *Config {
	return &Config{
		Paths:  paths,
		Format: format,
		Output: output,
		From:   from,
		To:     to,
	}
}

func NewStats() *Stats {
	return &Stats{
		TotalRequests:     0,
		MaxSizeResponse:   0,
		TotalSizeResponse: 0,
		SizeResponses:     make([]int, 0),
		CodeResponses:     make(map[int]int),
		ResourceRates:     make(map[string]int),
		DayDistribution:   make(map[string]*DateStat),
		Protocols:         make(map[string]struct{}),
	}
}
func NewDateStat(weekday string) *DateStat {
	return &DateStat{
		Weekday: weekday,
		Count:   1,
	}
}

func (s *Stats) GetProtocolsList() []string {
	list := make([]string, 0, len(s.Protocols))
	for p := range s.Protocols {
		list = append(list, p)
	}
	return list
}

func (s *Stats) GetFiles() []string {
	files := make([]string, 0)
	for k := range s.ResourceRates {
		files = append(files, k)
	}
	return files
}

func (s *Stats) GetResources() []string {
	sources := make([]string, 0)
	for k, v := range s.ResourceRates {
		sources = append(sources, fmt.Sprintf("SOURCE: %s - amount of requests: %v\n", k, v))
	}
	return sources
}

func (s *Stats) GetDayDistribution() []string {
	days := make([]string, 0)
	for k, v := range s.DayDistribution {
		days = append(days, fmt.Sprintf("DATE: %s - weekday: %s - amount of requests: %v\n", k, v.Weekday, v.Count))
	}
	return days
}

func (s *Stats) CalculateP95() int {
	sizes := s.SizeResponses
	if len(sizes) == 0 {
		return 0
	}

	sorted := make([]int, len(sizes))
	copy(sorted, sizes)
	sort.Ints(sorted)

	index := max(int(math.Ceil(0.95*float64(len(sorted))))-1, 0)
	if index >= len(sorted) {
		index = len(sorted) - 1
	}

	return sorted[index]
}
