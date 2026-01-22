package weather

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
)

type WeatherAPIClient struct {
	http *http.Client
	key  string
	host string
}

func NewWeatherAPIClient(hc *http.Client, key string) *WeatherAPIClient {
	return &WeatherAPIClient{
		http: hc,
		key:  key,
		host: "https://api.weatherapi.com/v1/current.json",
	}
}

type weatherAPIResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

func (c *WeatherAPIClient) TempC(ctx context.Context, location string) (float64, error) {
	q := url.Values{}
	q.Set("key", c.key)
	q.Set("q", location)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.host+"?"+q.Encode(), nil)
	if err != nil {
		return 0, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, errors.New("not found")
	}

	var body weatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return 0, err
	}

	if body.Current.TempC == 0 && body.Current.TempC != 0 { // unreachable; kept for completeness
		return 0, errors.New("not found")
	}

	return body.Current.TempC, nil
}
