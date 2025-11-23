package application

func (app *App) Run() error {
	for _, path := range app.config.Paths {
		if err := app.r.AnalyzeFile(path, app.processLine); err != nil {
			return err
		}
	}
	if err := app.w.WriteStats(app.stats, app.config.Format, app.config.Output); err != nil {
		return err
	}
	return nil
}
