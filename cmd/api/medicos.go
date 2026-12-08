package main

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/matialvarez7/tute-med/internal/data"
	"github.com/matialvarez7/tute-med/internal/validator"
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
		var badRequesErr *badRequestError
		switch {
		case errors.As(err, &badRequesErr):
			app.badRequestResponse(w, r, err)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	medico := &data.Medico{
		Nombre:       input.Nombre,
		Email:        input.Email,
		Telefono:     input.Telefono,
		Documento:    input.Documento,
		Especialidad: input.Especialidad,
		Direccion: data.Direccion{
			Calle:     input.Direccion.Calle,
			Numero:    input.Direccion.Numero,
			Localidad: input.Direccion.Localidad,
			Ciudad:    input.Direccion.Ciudad,
		},
	}

	v := validator.New()

	if data.ValidateMedico(v, medico); !v.Valid() {
		app.failedValidatonResponse(w, r, v.Errors)
		return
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
