package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"unicode/utf8"
)

func ParseJson(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		var syntaxError *json.SyntaxError
		if errors.As(err, &syntaxError) {
			return errors.New("La syntaxe du JSON n'est pas valide")
		} else if errors.Is(err, io.EOF) {
			return errors.New("Corps JSON manquant")
		} else {
			return fmt.Errorf("JSON invalide : %v", err)
		}
	}

	if decoder.Decode(&struct{}{}) != io.EOF {
		return errors.New("La syntaxe du JSON n'est pas valide")
	}

	return nil
}

func WriteJson(w http.ResponseWriter, statusCode int, response ApiResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

func ValidateTodoInput(todoInput TodoInput) error {
	if todoInput.Title == "" {
		return errors.New("le champ `title` ne peut pas être vide")
	} else if utf8.RuneCountInString(todoInput.Title) > 200 {
		return errors.New("le `title` est trop long (max 200)")
	}
	return nil
}
