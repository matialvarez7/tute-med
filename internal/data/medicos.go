package data

import "time"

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
