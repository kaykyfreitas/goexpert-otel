package serviceb

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/kaykyfreitas/goexpert-otel/internal/cep"
	"github.com/kaykyfreitas/goexpert-otel/internal/temperature"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "service-b"

type Handler struct {
	locations LocationFinder
	weather   WeatherFinder
	tracer    trace.Tracer
}

type weatherResponse struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

func NewHandler(locations LocationFinder, weather WeatherFinder) *Handler {
	return &Handler{
		locations: locations,
		weather:   weather,
		tracer:    otel.Tracer(tracerName),
	}
}

func NewMux(handler *Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("GET /{cep}", handler)
	return mux
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	zipcode := r.PathValue("cep")
	if !cep.Valid(zipcode) {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	city, err := h.findCity(r, zipcode)
	if err != nil {
		if errors.Is(err, ErrZipcodeNotFound) {
			http.Error(w, "can not find zipcode", http.StatusNotFound)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	tempC, err := h.findTemperature(r, city)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	converted := temperature.FromCelsius(tempC)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(weatherResponse{
		City:  city,
		TempC: converted.Celsius,
		TempF: converted.Fahrenheit,
		TempK: converted.Kelvin,
	})
}

func (h *Handler) findCity(r *http.Request, zipcode string) (string, error) {
	ctx, span := h.tracer.Start(r.Context(), "BuscaCEP")
	defer span.End()

	city, err := h.locations.FindCity(ctx, zipcode)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return "", err
	}
	return city, nil
}

func (h *Handler) findTemperature(r *http.Request, city string) (float64, error) {
	ctx, span := h.tracer.Start(r.Context(), "BuscaTemperatura")
	defer span.End()

	tempC, err := h.weather.CurrentTempC(ctx, city)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return 0, err
	}
	return tempC, nil
}
