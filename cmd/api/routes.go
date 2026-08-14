package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {

	router := httprouter.New()

	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthcheckHandler)
	router.HandlerFunc(http.MethodPost, "/v1/medicos", app.crearMedicoHandler)
	router.HandlerFunc(http.MethodGet, "/v1/medicos/:id", app.obtenerMedicoHandler)

	return router
}
