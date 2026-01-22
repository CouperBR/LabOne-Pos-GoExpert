package cep

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type ViaCEPClient struct {
	http    *http.Client
	baseURL string
}

func NewViaCEPClient(hc *http.Client) *ViaCEPClient {
	return &ViaCEPClient{http: hc, baseURL: "https://viacep.com.br/ws"}
}

type viaCEPResponse struct {
	Localidade string `json:"localidade"`
	Erro       bool   `json:"erro"`
}

func (c *ViaCEPClient) Lookup(ctx context.Context, cep string) (string, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("%s/%s/json/", c.baseURL, cep),
		nil,
	)
	if err != nil {
		return "", err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", errors.New("not found")
	}

	var body viaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}

	if body.Erro || body.Localidade == "" {
		return "", errors.New("not found")
	}

	return body.Localidade, nil
}
