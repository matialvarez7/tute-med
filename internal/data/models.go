package data

import (
	"database/sql"
	"errors"
)

var (
	ErrRecordNotFound = errors.New("record not found")
)

type Models struct {
	Medicos MedicoModel
}

func NewModels(db *sql.DB) Models {
	return Models{
		Medicos: MedicoModel{DB: db},
	}
}
