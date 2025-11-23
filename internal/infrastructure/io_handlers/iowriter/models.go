package iowriter

type IOWriter struct {
}

func NewWriter() *IOWriter {
	return &IOWriter{}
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
