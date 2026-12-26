package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {

	router := httprouter.New()

	router.NotFound = http.HandlerFunc(app.notFoundResponse)

	router.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowedResponse)

	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthcheckHandler)
	router.HandlerFunc(http.MethodPost, "/v1/medicos", app.crearMedicoHandler)
	router.HandlerFunc(http.MethodGet, "/v1/medicos/:id", app.obtenerMedicoHandler)
	router.HandlerFunc(http.MethodPut, "/v1/medicos/:id", app.actualizarMedicohandler)
	router.HandlerFunc(http.MethodDelete, "/v1/medicos/:id", app.eliminarMedicoHandler)

	return app.recoverPanic(router)
}
