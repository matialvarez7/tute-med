package main

import (
	"errors"
	"fmt"
	"net/http"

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

	medico := data.Medico{
		Nombre:       input.Nombre,
		Email:        input.Email,
		Telefono:     input.Telefono,
		Documento:    input.Documento,
		Especialidad: input.Especialidad,
	}

	v := validator.New()

	if data.ValidateMedico(v, medico); !v.Valid() {
		app.failedValidatonResponse(w, r, v.Errors)
		return
	}

	medico, err = app.models.Medicos.Insert(medico)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/medicos/%d", medico.ID))

	err = app.writeJSON(w, http.StatusCreated, envelope{"medico": medico}, headers)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) obtenerMedicoHandler(w http.ResponseWriter, r *http.Request) {

	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	medico, err := app.models.Medicos.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"medico": medico}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) actualizarMedicohandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	medico, err := app.models.Medicos.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
			return
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	var input struct {
		Nombre       string `json:"nombre"`
		Email        string `json:"email"`
		Telefono     string `json:"telefono"`
		Documento    string `json:"documento"`
		Especialidad string `json:"especialidad"`
	}

	err = app.readJSON(w, r, &input)
	if err != nil {
		var badRequestErr *badRequestError
		switch {
		case errors.As(err, &badRequestErr):
			app.badRequestResponse(w, r, err)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	medico.Nombre = input.Nombre
	medico.Email = input.Email
	medico.Telefono = input.Telefono
	medico.Documento = input.Documento
	medico.Especialidad = input.Especialidad

	v := validator.New()

	if data.ValidateMedico(v, medico); !v.Valid() {
		app.failedValidatonResponse(w, r, v.Errors)
		return
	}

	medico, err = app.models.Medicos.Update(medico)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"medico": medico}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}

func (app *application) eliminarMedicoHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	err = app.models.Medicos.Delete(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
			return
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"message": "médico eliminado exitosamente"}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
