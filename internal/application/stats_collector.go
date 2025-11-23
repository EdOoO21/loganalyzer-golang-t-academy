package application

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
)

func (app *App) setStats(data *LogData) {
	app.stats.TotalRequests += 1
	app.stats.MaxSizeResponse = max(app.stats.MaxSizeResponse, data.bodyBytesSend)
	app.stats.TotalSizeResponse += data.bodyBytesSend
	app.stats.SizeResponses = append(app.stats.SizeResponses, data.bodyBytesSend)
	app.stats.CodeResponses[data.statusCode] += 1
	app.stats.ResourceRates[data.resoursePath] += 1
	date := data.timeLocal.Format("2006-01-02")
	if _, ok := app.stats.DayDistribution[date]; !ok {
		app.stats.DayDistribution[date] = domain.NewDateStat(data.timeLocal.Weekday().String())
	} else {
		app.stats.DayDistribution[date].Count += 1
	}
	app.stats.Protocols[data.protocol] = struct{}{}
}

func (app *App) processLine(matches []string) error {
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
	timeLocal, err := app.p.ParseTime(matches[3])
	if err != nil {
		return err
	}

	statusCode, err := app.p.ParseInt(matches[7])
	if err != nil {
		return err
	}

	bodyBytesSend, err := app.p.ParseInt(matches[8])
	if err != nil {
		return err
	}

	if !((timeLocal.After(app.config.From) || app.config.From.IsZero()) &&
		(timeLocal.Before(app.config.To) || app.config.To.IsZero())) {
		return nil
	}

	data := &LogData{
		addrRemote:    matches[1],
		userRemote:    matches[2],
		timeLocal:     *timeLocal,
		methodHTTP:    matches[4],
		resoursePath:  matches[5],
		protocol:      matches[6],
		statusCode:    statusCode,
		bodyBytesSend: bodyBytesSend,
		refererHTTP:   matches[9],
		userAgentHTTP: matches[10],
	}
	app.setStats(data)
	return nil
}
