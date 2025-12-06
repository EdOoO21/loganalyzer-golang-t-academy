package application

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
)

type App struct {
	config *domain.Config
	p      Parser
	fa     FileAnalyzer
	sw     StatsWriter
}
