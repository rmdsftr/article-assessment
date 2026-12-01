package httpx

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type Kind int

const (
	KindBadRequest     Kind = 400
	KindNotFound       Kind = 404
	KindInternalServer Kind = 500
)

type AppError struct {
	Kind    Kind
	Message string
	Err     error
}

type ErrorEnvelop struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (ae *AppError) Error() string {
	return ae.Message
}

func (ae *AppError) Unwrap() error {
	return ae.Err
}

func errorResponse(w http.ResponseWriter, code int, msg string) {
	var body = ErrorEnvelop{
		Code:    code,
		Message: msg,
	}
	data, err := json.Marshal(body)
	if err != nil {
		log.Println(err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(data)
}

func WriteError(w http.ResponseWriter, err error) {
	var ae *AppError
	if errors.As(err, &ae) {
		errorResponse(w, int(ae.Kind), ae.Message)
		log.Printf("error: %v", err)
		if ae.Err != nil {
			log.Printf("%v", ae.Err)
		}
		return
	}
	log.Printf("error: %v", err)
	errorResponse(w, http.StatusInternalServerError, "Ada kesalahan pada server")
}
