package main

import "net/http"

func (app *application) bootstrapHandler(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	err := app.render(w, r, http.StatusOK, "bootstrap", data)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
}
