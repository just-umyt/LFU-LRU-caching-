package models

type Response struct {
	Message any
	Code    int
}

type ErrorResponse struct {
	Error string
	Code  int
}
