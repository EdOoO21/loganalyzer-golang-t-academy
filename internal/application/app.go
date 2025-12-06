package application

import "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"

func (a *App) Run() error {
	stats := domain.NewStats()
	for _, path := range a.config.Paths {

		file, err := a.fa.Open(path)
		if err != nil {
			return err
		}
		defer a.fa.Close(file)

		for matches := range a.fa.ReadLine(file) {
			data, err := a.p.ParseLogData(matches, a.config.From, a.config.To)
			if err != nil || data == nil {
				continue
			} // просто будем пропускать невалидные строки
			stats.SetStats(data)
		}

	}

	if err := a.sw.Write(stats, a.config.Output); err != nil {
		return err
	}
	return nil
}
