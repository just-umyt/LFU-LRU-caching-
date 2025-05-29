package models

type User struct {
	Key   string `form:"key"`
	Value string `form:"value"`
}

type UserRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
