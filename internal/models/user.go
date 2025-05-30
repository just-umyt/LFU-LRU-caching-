package models

type User struct {
	Key     string `json:"key"`
	Value   any    `json:"value"`
	Counter int    `json:"counter"`
}

type UserRequest struct {
	Key   string `form:"key"`
	Value any    `form:"value"`
}
