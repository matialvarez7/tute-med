package data

import (
	"time"

	"github.com/matialvarez7/tute-med/internal/validator"
)

type Direccion struct {
	Calle     string `json:"calle"`
	Numero    string `json:"numero"`
	Localidad string `json:"localidad"`
	Ciudad    string `json:"ciudad"`
}

type Medico struct {
	ID           int64     `json:"id"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
	Nombre       string    `json:"nombre"`
	Email        string    `json:"email"`
	Telefono     string    `json:"telefono"`
	Documento    string    `json:"documento"`
	Especialidad string    `json:"especialidad"`
	Direccion    Direccion `json:"direccion"`
}

func ValidateMedico(v *validator.Validator, medico *Medico) {
	v.Check(medico.Nombre != "", "nombre", "debe ingresar un nombre")
	v.Check(medico.Email != "", "email", "debe ingresar un email")
	v.Check(validator.Matches(medico.Email, validator.EmailRX), "email", "debe ingresar un email válido")
	v.Check(medico.Telefono != "", "telefono", "debe ingresar un teléfono")
	v.Check(medico.Documento != "", "documento", "debe ingresar un documento")
	v.Check(validator.Matches(medico.Documento, validator.DocumentoRX), "documento", "el documento debe ser númerico entre 7 y 8 caracteres")
	v.Check(medico.Especialidad != "", "especialidad", "debe ingresar una especialidad")
	v.Check(medico.Direccion.Calle != "", "calle", "debe ingresar una calle para la dirección")
	v.Check(medico.Direccion.Numero != "", "numero", "debe ingresar un número de calle")
	v.Check(medico.Direccion.Localidad != "", "localidad", "debe ingresar la localidad")
	v.Check(medico.Direccion.Ciudad != "", "ciudad", "debe ingresar una ciudad")
}
