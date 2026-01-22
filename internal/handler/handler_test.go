package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

type fakeCEP struct {
	city string
	err  error
}

func (f fakeCEP) Lookup(ctx context.Context, cep string) (string, error) { return f.city, f.err }

type fakeWeather struct {
	temp float64
	err  error
}

func (f fakeWeather) TempC(ctx context.Context, location string) (float64, error) {
	return f.temp, f.err
}

func setupRouter(h *Handler) http.Handler {
	r := chi.NewRouter()
	r.Get("/weather/{cep}", h.GetWeather)
	return r
}

func TestGetWeather_Success(t *testing.T) {
	h := New(fakeCEP{city: "Sao Paulo"}, fakeWeather{temp: 25})
	ts := httptest.NewServer(setupRouter(h))
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/weather/01001000")
	if err != nil {
		t.Fatalf("request error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var body response
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode error: %v", err)
	}

	if body.TempC != 25 || body.TempF != toF(25) || body.TempK != toK(25) {
		t.Fatalf("unexpected payload: %+v", body)
	}
}

func TestGetWeather_InvalidCEP(t *testing.T) {
	h := New(fakeCEP{}, fakeWeather{})
	ts := httptest.NewServer(setupRouter(h))
	defer ts.Close()

	resp, _ := http.Get(ts.URL + "/weather/abc")
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", resp.StatusCode)
	}
}

func TestGetWeather_NotFound(t *testing.T) {
	h := New(fakeCEP{err: context.Canceled}, fakeWeather{})
	ts := httptest.NewServer(setupRouter(h))
	defer ts.Close()

	resp, _ := http.Get(ts.URL + "/weather/01001000")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestGetWeather_WeatherNotFound(t *testing.T) {
	h := New(fakeCEP{city: "Sao Paulo"}, fakeWeather{err: errors.New("not found")})
	ts := httptest.NewServer(setupRouter(h))
	defer ts.Close()

	resp, _ := http.Get(ts.URL + "/weather/01001000")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}
