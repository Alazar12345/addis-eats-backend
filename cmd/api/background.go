package main

func (app *application) background(fn func()) {
	app.wg.Add(1)
	go func() {
		defer app.wg.Done()
		defer func() {
			if rec := recover(); rec != nil {
				app.logger.Error("background panic", "rec", rec)
			}
		}()
		fn()
	}()
}
