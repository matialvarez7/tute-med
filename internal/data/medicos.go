package data

import (
	"database/sql"
	"errors"
	"time"

	"github.com/matialvarez7/tute-med/internal/validator"
)

type Medico struct {
	ID           int64     `json:"id"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
	Nombre       string    `json:"nombre"`
	Email        string    `json:"email"`
	Telefono     string    `json:"telefono"`
	Documento    string    `json:"documento"`
	Especialidad string    `json:"especialidad"`
	Activo       bool      `json:"activo"`
}

func ValidateMedico(v *validator.Validator, medico Medico) {
	v.Check(medico.Nombre != "", "nombre", "debe ingresar un nombre")
	v.Check(medico.Email != "", "email", "debe ingresar un email")
	v.Check(validator.Matches(medico.Email, validator.EmailRX), "email", "debe ingresar un email válido")
	v.Check(medico.Telefono != "", "telefono", "debe ingresar un teléfono")
	v.Check(medico.Documento != "", "documento", "debe ingresar un documento")
	v.Check(validator.Matches(medico.Documento, validator.DocumentoRX), "documento", "el documento debe ser númerico entre 7 y 8 caracteres")
	v.Check(medico.Especialidad != "", "especialidad", "debe ingresar una especialidad")
}

type MedicoModel struct {
	DB *sql.DB
}

func (m *MedicoModel) Insert(medico Medico) (Medico, error) {
	query := `
	INSERT INTO medicos (nombre, email, telefono, documento, especialidad)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, created_at, updated_at, activo`

	args := []any{medico.Nombre, medico.Email, medico.Telefono, medico.Documento, medico.Especialidad}

	err := m.DB.QueryRow(query, args...).Scan(&medico.ID, &medico.CreatedAt, &medico.UpdatedAt, &medico.Activo)
	return medico, err
}

func (m *MedicoModel) Get(id int) (Medico, error) {
	if id < 1 {
		return Medico{}, ErrRecordNotFound
	}

	query := `
	SELECT id, nombre, email, telefono, documento, especialidad, activo
	FROM medicos
	WHERE id = $1`

	var medico Medico

	err := m.DB.QueryRow(query, id).Scan(
		&medico.ID,
		&medico.Nombre,
		&medico.Email,
		&medico.Telefono,
		&medico.Documento,
		&medico.Especialidad,
		&medico.Activo,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return Medico{}, ErrRecordNotFound
		default:
			return Medico{}, err
		}
	}
	return medico, nil
}

func (m *MedicoModel) Update(medico Medico) (Medico, error) {
	return Medico{}, nil
}

func (m *MedicoModel) Delete(id int) error {
	return nil
}
