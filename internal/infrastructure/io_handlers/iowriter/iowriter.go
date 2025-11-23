package iowriter

import (
	"encoding/json"
	"fmt"
	"os"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
)

func (w *IOWriter) WriteStats(stats *domain.Stats, format, output string) error {
	switch format {
	case "json":
		if err := w.writeJson(stats, output); err != nil {
			return err
		}
	case "markdown":
		if err := w.writeMarkdown(stats, output); err != nil {
			return err
		}
	default:
		return fmt.Errorf("no such format") // такого не может быть,
		// потому что при парсинге все проверки уже проводятся
		// но оставим на всякий
	}
	return nil
}

func (w *IOWriter) writeJson(stats *domain.Stats, output string) error {
	resourceRates := make([]ResourseRates, 0)
	for k, v := range stats.ResourceRates {
		resourceRates = append(resourceRates, ResourseRates{
			Resource:           k,
			TotalRequestsCount: v,
		})
	}

	average := 0
	if stats.TotalRequests > 0 {
		average = stats.TotalSizeResponse / stats.TotalRequests
	}
	responseSizeInBytes := map[string]int{
		"average": average,
		"max":     stats.MaxSizeResponse,
		"p95":     stats.CalculateP95(),
	}

	responseCodes := make([]map[string]int, 0)
	for k, v := range stats.CodeResponses {
		responseCodes = append(responseCodes, map[string]int{
			"code":                k,
			"totalResponsesCount": v,
		})
	}

	requestsPerDate := make([]RequestsPerDate, 0)
	for k, stru := range stats.DayDistribution {
		percetage := 0.0
		if stats.TotalRequests > 0 {
			percetage = (float64(stru.Count) * 100.0) / float64(stats.TotalRequests)
		}
		requestsPerDate = append(requestsPerDate, RequestsPerDate{
			Date:                    k,
			Weekday:                 stru.Weekday,
			TotalRequestsCount:      stru.Count,
			TotalRequestsPercentage: percetage,
		})
	}

	data := map[string]any{
		"files":               stats.GetFiles(),
		"totalRequestsCount":  stats.TotalRequests,
		"responseSizeInBytes": responseSizeInBytes,
		"resources":           resourceRates,
		"responseCodes":       responseCodes,
		"requestsPerDate":     requestsPerDate,
		"uniqueProtocols":     stats.GetProtocolsList(),
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(output, jsonData, 0644)
	if err != nil {
		return err
	}

	return nil
}

func (w *IOWriter) writeMarkdown(stats *domain.Stats, output string) error {
	// дописать остальные данные
	avg := 0
	if stats.TotalRequests > 0 {
		avg = stats.TotalSizeResponse / stats.TotalRequests
	}

	content := fmt.Sprintf(`Log Statistics:
- Files:
%v
- Total: %d requests
- Avg size: %d bytes
- Max size: %d bytes
- P95: %d bytes
- Resource rates:
%v
- Response codes:
%v
- Requests by dates:
%v
- Protocols:
%v
`,
		stats.GetFiles(),
		stats.TotalRequests,
		avg,
		stats.MaxSizeResponse,
		stats.CalculateP95(),
		stats.GetResources(),
		stats.CodeResponses,
		stats.GetDayDistribution(),
		stats.GetProtocolsList(),
	)

	return os.WriteFile(output, []byte(content), 0644)
}
