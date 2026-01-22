package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/CouperBR/labgooglecloud/internal/cep"
	"github.com/CouperBR/labgooglecloud/internal/handler"
	"github.com/CouperBR/labgooglecloud/internal/weather"
)

func main() {
	apiKey := os.Getenv("WEATHERAPI_KEY")
	if apiKey == "" {
		log.Fatal("WEATHERAPI_KEY is required")
	}

	httpClient := &http.Client{Timeout: 5 * time.Second}

	cepClient := cep.NewViaCEPClient(httpClient)
	weatherClient := weather.NewWeatherAPIClient(httpClient, apiKey)

	h := handler.New(cepClient, weatherClient)

	r := chi.NewRouter()
	r.Get("/weather/{cep}", h.GetWeather)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("healthy"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Printf("listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
