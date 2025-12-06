package domain

import (
	"math"
	"sort"
)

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

func (s *Stats) GetResourceRates() []ResourseRates {
	resourceRates := make([]ResourseRates, 0)
	for k, v := range s.ResourceRates {
		resourceRates = append(resourceRates, ResourseRates{
			Resource:           k,
			TotalRequestsCount: v,
		})
	}
	return resourceRates
}

func (s *Stats) GetResponseSizeInBytes() map[string]int {
	average := 0
	if s.TotalRequests > 0 {
		average = s.TotalSizeResponse / s.TotalRequests
	}
	responseSizeInBytes := map[string]int{
		"average": average,
		"max":     s.MaxSizeResponse,
		"p95":     s.calculateP95(),
	}
	return responseSizeInBytes
}

func (s *Stats) GetResponseCodes() []map[string]int {
	responseCodes := make([]map[string]int, 0)
	for k, v := range s.CodeResponses {
		responseCodes = append(responseCodes, map[string]int{
			"code":                k,
			"totalResponsesCount": v,
		})
	}
	return responseCodes
}

func (s *Stats) GetRequestsPerDate() []RequestsPerDate {
	requestsPerDate := make([]RequestsPerDate, 0)
	for k, stru := range s.DayDistribution {
		percetage := 0.0
		if s.TotalRequests > 0 {
			percetage = (float64(stru.Count) * 100.0) / float64(s.TotalRequests)
		}
		requestsPerDate = append(requestsPerDate, RequestsPerDate{
			Date:                    k,
			Weekday:                 stru.Weekday,
			TotalRequestsCount:      stru.Count,
			TotalRequestsPercentage: percetage,
		})
	}
	return requestsPerDate
}

func (s *Stats) DataToMap() map[string]any {
	data := map[string]any{
		"files":               s.GetFiles(),
		"totalRequestsCount":  s.TotalRequests,
		"responseSizeInBytes": s.GetResponseSizeInBytes(),
		"resources":           s.GetResourceRates(),
		"responseCodes":       s.GetResponseCodes(),
		"requestsPerDate":     s.GetRequestsPerDate(),
		"uniqueProtocols":     s.GetProtocolsList(),
	}
	return data
}

func (s *Stats) SetStats(data *LogData) {
	s.TotalRequests += 1
	s.MaxSizeResponse = max(s.MaxSizeResponse, data.bodyBytesSend)
	s.TotalSizeResponse += data.bodyBytesSend
	s.SizeResponses = append(s.SizeResponses, data.bodyBytesSend)
	s.CodeResponses[data.statusCode] += 1
	s.ResourceRates[data.resoursePath] += 1
	date := data.timeLocal.Format("2006-01-02")
	if _, ok := s.DayDistribution[date]; !ok {
		s.DayDistribution[date] = NewDateStat(data.timeLocal.Weekday().String())
	} else {
		s.DayDistribution[date].Count += 1
	}
	s.Protocols[data.protocol] = struct{}{}
}

func (s *Stats) calculateP95() int {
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
