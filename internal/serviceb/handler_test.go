package serviceb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubLocation struct {
	city string
	err  error
}

func (s stubLocation) FindCity(context.Context, string) (string, error) {
	return s.city, s.err
}

type stubWeather struct {
	temp float64
	err  error
}

func (s stubWeather) CurrentTempC(context.Context, string) (float64, error) {
	return s.temp, s.err
}

func TestHandlerSuccess(t *testing.T) {
	t.Parallel()

	handler := NewHandler(
		stubLocation{city: "São Paulo"},
		stubWeather{temp: 28.5},
	)

	req := httptest.NewRequest(http.MethodGet, "/01310100", nil)
	rec := httptest.NewRecorder()
	NewMux(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body weatherResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.City != "São Paulo" || body.TempC != 28.5 || body.TempF != 83.3 || body.TempK != 301.65 {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestHandlerInvalidZipcode(t *testing.T) {
	t.Parallel()

	handler := NewHandler(stubLocation{}, stubWeather{})
	req := httptest.NewRequest(http.MethodGet, "/123", nil)
	rec := httptest.NewRecorder()
	NewMux(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	if got := rec.Body.String(); got != "invalid zipcode\n" {
		t.Fatalf("body = %q, want invalid zipcode", got)
	}
}

func TestHandlerZipcodeNotFound(t *testing.T) {
	t.Parallel()

	handler := NewHandler(stubLocation{err: ErrZipcodeNotFound}, stubWeather{})
	req := httptest.NewRequest(http.MethodGet, "/00000000", nil)
	rec := httptest.NewRecorder()
	NewMux(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if got := rec.Body.String(); got != "can not find zipcode\n" {
		t.Fatalf("body = %q, want can not find zipcode", got)
	}
}

func TestHandlerWeatherError(t *testing.T) {
	t.Parallel()

	handler := NewHandler(
		stubLocation{city: "São Paulo"},
		stubWeather{err: errors.New("weather down")},
	)
	req := httptest.NewRequest(http.MethodGet, "/01310100", nil)
	rec := httptest.NewRecorder()
	NewMux(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
