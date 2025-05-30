package utils

import (
	"encoding/json"
	"homework_4/internal/models"
	"log"
	"net/http"
)

func Error(w http.ResponseWriter, err error, code int) {
	w.WriteHeader(code)

	res := models.ErrorResponse{
		Error: err.Error(),
		Code:  code,
	}

	err = json.NewEncoder(w).Encode(res)
	if err != nil {
		log.Println(err)
	}
}

func SuccesResponse(w http.ResponseWriter, msg any) {
	res := models.Response{
		Message: msg,
		Code:    http.StatusOK,
	}

	err := json.NewEncoder(w).Encode(res)
	if err != nil {
		log.Println(err)
	}
}
