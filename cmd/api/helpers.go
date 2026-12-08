package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
)

func (app *application) readIDParam(r *http.Request) (int64, error) {

	params := httprouter.ParamsFromContext(r.Context())

	id, err := strconv.ParseInt(params.ByName("id"), 10, 64)
	if err != nil {
		return 0, errors.New("invalid id parameter")
	}

	return id, nil
}

type envelope map[string]any

func (app *application) writeJSON(w http.ResponseWriter, status int, data envelope, headers http.Header) error {

	opts := []json.Options{
		json.Deterministic(true),
		jsontext.Multiline(true),
	}

	js, err := json.Marshal(data, opts...)
	if err != nil {
		return err
	}

	js = append(js, '\n')

	for key, values := range headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)

	return nil
}

func (app *application) readJSON(w http.ResponseWriter, r *http.Request, dst any) error {

	maxBytes := 1_048_576
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxBytes))
	err := json.UnmarshalRead(r.Body, dst, json.RejectUnknownMembers(true))
	if err != nil {
		var synError *jsontext.SyntacticError
		var semErr *json.SemanticError
		var maxBytesError *http.MaxBytesError

		switch {
		case errors.As(err, &synError):
			return convertSyntaticErrorToBadRequest(synError)
		case errors.As(err, &semErr) && isClientSemanticError(semErr):
			return convertSemanticErrorToBadRequest(semErr)
		case errors.As(err, &maxBytesError):
			return convertMaxBytesErrorToBadRequest(maxBytesError)
		default:
			return err
		}
	}

	return nil
}

func convertSyntaticErrorToBadRequest(synErr *jsontext.SyntacticError) *badRequestError {
	if errors.Is(synErr, io.ErrUnexpectedEOF) && synErr.ByteOffset == 0 {
		return &badRequestError{Message: "request body must not be empty"}
	}

	var buf strings.Builder

	pointer := string(synErr.JSONPointer)
	if pointer == "" {
		pointer = "request body"
	}

	fmt.Fprintf(&buf, "%s contains malformed JSON", pointer)

	offset := synErr.ByteOffset
	if offset > 0 {
		fmt.Fprintf(&buf, " at position %d", offset)
	}

	detail := synErr.Err.Error()
	if detail == "unexpected EOF" {
		detail = "unexpected end of JSON"
	}
	fmt.Fprintf(&buf, ": %s", detail)

	return &badRequestError{Message: buf.String()}
}

func isClientSemanticError(semErr *json.SemanticError) bool {

	if semErr.Err != nil {
		msgs := []string{
			"ambiguous object member name",
			"cannot derive concrete type for nil interface with finite type set",
			"Go struct has no exported fields",
			"value must be passed as a non-nil pointer reference",
		}
		if slices.Contains(msgs, semErr.Err.Error()) {
			return false
		}
	}

	if semErr.ByteOffset == 0 && semErr.JSONKind != jsontext.KindBeginObject {
		return true
	}

	if semErr.ByteOffset > 0 {
		return true
	}

	return false
}

func convertSemanticErrorToBadRequest(semErr *json.SemanticError) *badRequestError {
	if errors.Is(semErr, json.ErrUnknownName) {
		return &badRequestError{
			Message: fmt.Sprintf("request body contains unknown key %s", semErr.JSONPointer),
		}
	}

	var buf strings.Builder

	pointer := string(semErr.JSONPointer)
	if pointer == "" {
		pointer = "request body"
	}

	fmt.Fprintf(&buf, "%s contains an unsupported JSON type or invalid value", pointer)

	offset := semErr.ByteOffset
	if offset > 0 {
		fmt.Fprintf(&buf, " at position %d", offset)
	}

	return &badRequestError{Message: buf.String()}
}

func convertMaxBytesErrorToBadRequest(maxBytesErr *http.MaxBytesError) *badRequestError {
	return &badRequestError{
		Message: fmt.Sprintf("request body must not be larger than %d bytes", maxBytesErr.Limit),
	}
}
