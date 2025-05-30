package controller

import (
	"encoding/json"
	"errors"
	"homework_4/internal/datasource"
	"homework_4/internal/models"
	"homework_4/internal/utils"
	"net/http"
)

type Client struct {
	source datasource.Datasource
}

func NewClient(source datasource.Datasource) *Client {
	return &Client{source: source}
}

// TODO: http handler and server

func (c *Client) Get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	ctx := r.Context()

	key := r.URL.Query().Get("key")

	if len(key) < 1 {
		utils.Error(w, errors.New("key is empty"), http.StatusNotFound)

		return
	}

	data, err := c.source.Get(ctx, key)
	if err != nil {
		utils.Error(w, err, http.StatusNotFound)

		return
	}

	utils.SuccesResponse(w, data)
}

func (c *Client) Set(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var reqBody models.UserRequest

	err := json.NewDecoder(r.Body).Decode(&reqBody)
	if err != nil {
		utils.Error(w, err, http.StatusBadRequest)
		return
	}

	if len(reqBody.Key) < 1 && reqBody.Value == nil {
		utils.Error(w, errors.New("key or value is emtpty"), http.StatusBadRequest)

		return
	}

	if err = c.source.Set(r.Context(), reqBody.Key, reqBody.Value); err != nil {
		utils.Error(w, err, http.StatusBadRequest)

		return
	}

	utils.SuccesResponse(w, reqBody)
}

// ["LRUCache, capacity=2", "put, [1, 1]", "put, [2,2]", "get=1", "put, [3,3]", "get=2", "put, [4,4]", "get=1", "get=3", "get=4"]

// Expected result: [null, null, 1, null, not found, null, not found, 3, 4]
