package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/matialvarez7/tute-med/internal/data"
)

func (app *application) crearMedicoHandler(w http.ResponseWriter, r *http.Request) {

	var input struct {
		Nombre       string `json:"nombre"`
		Email        string `json:"email"`
		Telefono     string `json:"telefono"`
		Documento    string `json:"documento"`
		Especialidad string `json:"especialidad"`
		Direccion    struct {
			Calle     string `json:"calle"`
			Numero    string `json:"numero"`
			Localidad string `json:"localidad"`
			Ciudad    string `json:"ciudad"`
		} `json:"direccion"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
	}

	fmt.Fprintf(w, "%+v\n", input)
}

func (app *application) obtenerMedicoHandler(w http.ResponseWriter, r *http.Request) {

	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	medico := data.Medico{
		ID:           id,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		Nombre:       "Cosme Fulanito",
		Email:        "cosme@prueba.com",
		Telefono:     "1123456789",
		Documento:    "12345678",
		Especialidad: "Clínico",
		Direccion: data.Direccion{
			Calle:     "Calle falsa",
			Numero:    "123",
			Localidad: "Springfield",
			Ciudad:    "Springfield",
		},
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"medico": medico}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
