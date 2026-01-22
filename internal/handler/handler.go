package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/go-chi/chi/v5"
)

type CEPClient interface {
	Lookup(ctx context.Context, cep string) (string, error)
}

type WeatherClient interface {
	TempC(ctx context.Context, location string) (float64, error)
}

type Handler struct {
	cep     CEPClient
	weather WeatherClient
	reCEP   *regexp.Regexp
}

func New(c CEPClient, w WeatherClient) *Handler {
	return &Handler{
		cep:     c,
		weather: w,
		reCEP:   regexp.MustCompile(`^\d{8}$`),
	}
}

type response struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

func (h *Handler) GetWeather(w http.ResponseWriter, r *http.Request) {
	cep := chi.URLParam(r, "cep")

	if !h.reCEP.MatchString(cep) {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	city, err := h.cep.Lookup(r.Context(), cep)
	if err != nil {
		http.Error(w, "can not find zipcode", http.StatusNotFound)
		return
	}

	tempC, err := h.weather.TempC(r.Context(), city)
	if err != nil {
		http.Error(w, "can not find zipcode", http.StatusNotFound)
		return
	}

	resp := response{
		TempC: tempC,
		TempF: toF(tempC),
		TempK: toK(tempC),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func toF(c float64) float64 {
	return c*1.8 + 32
}

func toK(c float64) float64 {
	return c + 273
}
