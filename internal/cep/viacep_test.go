package cep

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLookupSuccess(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws/01001000/json/" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Write([]byte(`{"localidade":"Sao Paulo","erro":false}`))
	}))
	defer ts.Close()

	c := &ViaCEPClient{http: ts.Client(), baseURL: ts.URL + "/ws"}
	ctx := context.Background()
	loc, err := c.Lookup(ctx, "01001000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if loc != "Sao Paulo" {
		t.Fatalf("unexpected loc: %s", loc)
	}
}

func TestLookupErroFlag(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"erro":true}`))
	}))
	defer ts.Close()

	c := &ViaCEPClient{http: ts.Client(), baseURL: ts.URL + "/ws"}
	if _, err := c.Lookup(context.Background(), "00000000"); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLookupHTTPError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer ts.Close()

	c := &ViaCEPClient{http: ts.Client(), baseURL: ts.URL + "/ws"}
	if _, err := c.Lookup(context.Background(), "00000000"); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLookupEmptyLocalidade(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"localidade":""}`))
	}))
	defer ts.Close()

	c := &ViaCEPClient{http: ts.Client(), baseURL: ts.URL + "/ws"}
	if _, err := c.Lookup(context.Background(), "01001000"); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLookupInvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{invalid`))
	}))
	defer ts.Close()

	c := &ViaCEPClient{http: ts.Client(), baseURL: ts.URL + "/ws"}
	if _, err := c.Lookup(context.Background(), "01001000"); err == nil {
		t.Fatal("expected error, got nil")
	}
}
