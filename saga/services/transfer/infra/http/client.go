package http

import (
	"bytes"
	"encoding/json"
	"net/http"

	tdto "github.com/kapbit/examples-go/saga/services/transfer/dto"
)

// Client is a HTTP client for the transfer service.
type Client struct {
	url string
}

func MakeClient(url string) *Client {
	return &Client{url: url}
}

func (c *Client) Transfer(input tdto.Input) (result tdto.Result, err error) {
	body, err := json.Marshal(input)
	if err != nil {
		return
	}
	resp, err := http.Post(c.url+"/transfer", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return
	}
	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&result)
	return
}
