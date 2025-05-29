package utils

import (
	"encoding/json"
	"homework_4/internal/models"
	"net/http"
)

func Error(w http.ResponseWriter, err error, code int) {
	res := models.ErrorResponse{
		Error: err.Error(),
		Code:  code,
	}

	json.NewEncoder(w).Encode(res)
}

func SuccesResponse(w http.ResponseWriter, msg any) {
	res := models.Response{
		Message: msg,
		Code:    http.StatusOK,
	}

	json.NewEncoder(w).Encode(res)
}
