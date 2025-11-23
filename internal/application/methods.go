package application

import "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"

func NewApp(config *domain.Config, stats *domain.Stats, p Parser, r Reader, w Writer) *App {
	return &App{
		config: config,
		stats:  stats,
		p:      p,
		r:      r,
		w:      w,
	}
}
