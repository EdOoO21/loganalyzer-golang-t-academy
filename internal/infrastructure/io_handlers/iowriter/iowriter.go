package iowriter

import (
	"encoding/json"
	"fmt"
	"os"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
)

func (j *JsonWriter) Write(stats *domain.Stats, output string) error {

	data := stats.DataToMap()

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

func (w *MDWriter) Write(stats *domain.Stats, output string) error {
	content := fmt.Sprintf(`Log Statistics:
- Files:
%v
- Total: %d requests
- Responses total sizes:
%v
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
		stats.GetResponseSizeInBytes(),
		stats.GetResourceRates(),
		stats.GetResponseCodes(),
		stats.GetRequestsPerDate(),
		stats.GetProtocolsList(),
	)

	return os.WriteFile(output, []byte(content), 0644)
}
