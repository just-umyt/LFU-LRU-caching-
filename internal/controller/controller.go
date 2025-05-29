package controller

import (
	"encoding/json"
	"errors"
	"homework_4/internal/datasource"
	"homework_4/internal/models"
	"homework_4/internal/utils"
	"log"
	"net/http"
	"time"
)

type Client struct {
	source datasource.Datasource
}

func NewClient(source datasource.Datasource) *Client {
	return &Client{source: source}
}

// TODO: http handler and server

func (c *Client) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	key := r.URL.Query().Get("key")

	w.Header().Set("Content-Type", "application/json")

	if len(key) < 1 {
		utils.Error(w, errors.New("key is empty"), http.StatusNotFound)

		return
	}

	data, err := c.source.Get(ctx, key)
	if err != nil {
		utils.Error(w, err, http.StatusNotFound)

		return
	}

	str, ok := data.(string)
	if !ok {
		utils.Error(w, errors.New("fail convert any to string"), http.StatusInternalServerError)
		log.Println("fail convert any to string, ", time.Now())

		return
	}

	utils.SuccesResponse(w, str)
}

func (c *Client) Set(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var reqBody models.UserRequest

	err := json.NewDecoder(r.Body).Decode(&reqBody)
	if err != nil {
		utils.Error(w, err, http.StatusBadRequest)
		return
	}

	if len(reqBody.Key) < 1 && len(reqBody.Value) < 1 {
		utils.Error(w, errors.New("key or value is emtpty"), http.StatusBadRequest)

		return
	}

	if err = c.source.Set(r.Context(), reqBody.Key, reqBody.Value); err != nil {
		utils.Error(w, err, http.StatusBadRequest)

		return
	}

	utils.SuccesResponse(w, reqBody)
}
