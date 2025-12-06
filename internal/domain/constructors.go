package domain

import "time"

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

func NewLogData(matches []string, timeLocal time.Time, statusCode, bodyBytesSend int) *LogData {
	// 0 - вся строка целиком
	// 1 - remote_addr       ("93.180.71.3")
	// 2 - remote_user       ("-")
	// 3 - time_local        ("17/May/2015:08:05:32 +0000")
	// 4 - method            ("GET")
	// 5 - path              ("/downloads/product_1")
	// 6 - protocol          ("HTTP/1.1")
	// 7 - status            ("304")
	// 8 - body_bytes_sent   ("0" или "-")
	// 9 - http_referer      (строка в кавычках, может быть "-" или URL)
	// 10 - http_user_agent  (User-Agent строка)

	return &LogData{
		addrRemote:    matches[1],
		userRemote:    matches[2],
		timeLocal:     timeLocal,
		methodHTTP:    matches[4],
		resoursePath:  matches[5],
		protocol:      matches[6],
		statusCode:    statusCode,
		bodyBytesSend: bodyBytesSend,
		refererHTTP:   matches[9],
		userAgentHTTP: matches[10],
	}
}

func NewDateStat(weekday string) *DateStat {
	return &DateStat{
		Weekday: weekday,
		Count:   1,
	}
}
