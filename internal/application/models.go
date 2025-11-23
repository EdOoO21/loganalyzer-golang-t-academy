package application

import (
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
)

type App struct {
	config *domain.Config
	stats  *domain.Stats
	p      Parser
	r      Reader
	w      Writer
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
