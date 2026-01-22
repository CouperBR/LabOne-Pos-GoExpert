package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTempCSuccess(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "key" || r.URL.Query().Get("q") != "Sao Paulo" {
			t.Fatalf("unexpected query: %s", r.URL.String())
		}
		w.Write([]byte(`{"current":{"temp_c":22.5}}`))
	}))
	defer ts.Close()

	c := NewWeatherAPIClient(ts.Client(), "key")
	c.host = ts.URL

	temp, err := c.TempC(context.Background(), "Sao Paulo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if temp != 22.5 {
		t.Fatalf("unexpected temp: %v", temp)
	}
}

func TestTempCHTTPError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad", http.StatusBadRequest)
	}))
	defer ts.Close()

	c := NewWeatherAPIClient(ts.Client(), "key")
	c.host = ts.URL

	if _, err := c.TempC(context.Background(), "Sao Paulo"); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestTempCDecodeError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{invalid`))
	}))
	defer ts.Close()

	c := NewWeatherAPIClient(ts.Client(), "key")
	c.host = ts.URL

	if _, err := c.TempC(context.Background(), "Sao Paulo"); err == nil {
		t.Fatal("expected error, got nil")
	}
}
