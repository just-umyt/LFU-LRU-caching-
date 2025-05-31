package models

type User struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

type UserRequest struct {
	Key   string `form:"key"`
	Value any    `form:"value"`
}
