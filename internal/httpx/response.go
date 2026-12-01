package httpx

import (
	"encoding/json"
	"log"
	"net/http"
)

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func WriteResponse(w http.ResponseWriter, code int, msg string, data any) {
	body := Response{
		Code:    code,
		Message: msg,
		Data:    data,
	}
	res, err := json.Marshal(body)
	if err != nil {
		log.Printf("gagal mem-parsing body response : %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(res)
}
