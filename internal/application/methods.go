package application

import "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"

func NewApp(config *domain.Config, stats *domain.Stats, p Parser, fa FileAnalyzer, sw StatsWriter) *App {
	return &App{
		config: config,
		p:      p,
		fa:     fa,
		sw:     sw,
	}
}
