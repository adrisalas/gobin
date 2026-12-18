package main

import (
	"errors"
	"fmt"
	"net/http"
	"text/template"
	"uuid"

	"github.com/adrisalas/gobin/internal/models"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")
	bins, err := app.bins.Latest()
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	for _, bin := range bins {
		fmt.Fprintf(w, "%+v\n", bin)
	}
	// files := []string{
	// 	"./assets/html/base.html",
	// 	"./assets/html/partials/nav.html",
	// 	"./assets/html/pages/home.html",
	// }

	// ts, err := template.ParseFiles(files...)
	// if err != nil {
	// 	app.serverError(w, r, err)
	// 	return
	// }

	// err = ts.ExecuteTemplate(w, "base", nil)
	// if err != nil {
	// 	app.serverError(w, r, err)
	// 	return
	// }
}

func (app *application) binView(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil || id == uuid.Nil() {
		http.NotFound(w, r)
		return
	}

	bin, err := app.bins.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrNoRecord):
			http.NotFound(w, r)
		default:
			app.serverError(w, r, err)
		}
	}

	files := []string{
		"./assets/html/base.html",
		"./assets/html/partials/nav.html",
		"./assets/html/pages/view.html",
	}
	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	data := templateData{
		Bin: bin,
	}
	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		app.serverError(w, r, err)
	}
}

func (app *application) newBinForm(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display form to create bin..."))
}

func (app *application) createBin(w http.ResponseWriter, r *http.Request) {
	title := "0 test"
	content := "some dummy content for text generic"
	daysToExpire := 7

	id, err := app.bins.Insert(title, content, daysToExpire)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/bin/view/%v", id), http.StatusSeeOther)
}
