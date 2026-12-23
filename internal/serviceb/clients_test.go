package serviceb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestViaCEPFindCity(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/01310100/json/" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"localidade":"São Paulo"}`))
	}))
	t.Cleanup(server.Close)

	client := NewViaCEP(server.Client())
	client.BaseURL = server.URL

	city, err := client.FindCity(context.Background(), "01310100")
	if err != nil {
		t.Fatalf("FindCity: %v", err)
	}
	if city != "São Paulo" {
		t.Fatalf("city = %q, want São Paulo", city)
	}
}

func TestViaCEPNotFound(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"erro": true}`))
	}))
	t.Cleanup(server.Close)

	client := NewViaCEP(server.Client())
	client.BaseURL = server.URL

	_, err := client.FindCity(context.Background(), "00000000")
	if !errors.Is(err, ErrZipcodeNotFound) {
		t.Fatalf("err = %v, want ErrZipcodeNotFound", err)
	}
}

func TestWeatherAPICurrentTempC(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "São Paulo" {
			t.Fatalf("q = %s", r.URL.Query().Get("q"))
		}
		if r.URL.Query().Get("key") != "test-key" {
			t.Fatalf("key = %s", r.URL.Query().Get("key"))
		}
		_, _ = w.Write([]byte(`{"current":{"temp_c":28.5}}`))
	}))
	t.Cleanup(server.Close)

	client := NewWeatherAPI("test-key", server.Client())
	client.BaseURL = server.URL

	temp, err := client.CurrentTempC(context.Background(), "São Paulo")
	if err != nil {
		t.Fatalf("CurrentTempC: %v", err)
	}
	if temp != 28.5 {
		t.Fatalf("temp = %v, want 28.5", temp)
	}
}
