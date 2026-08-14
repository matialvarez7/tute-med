package main

import (
	"fmt"
	"net/http"
)

func (app *application) crearMedicoHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Crea un nuevo médico")
}

func (app *application) obtenerMedicoHandler(w http.ResponseWriter, r *http.Request) {

	id, err := app.readIDParam(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	fmt.Fprintf(w, "muestra los detalles del médico %d\n", id)
}
