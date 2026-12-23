package servicea

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/kaykyfreitas/goexpert-otel/internal/cep"
)

type WeatherClient interface {
	GetWeather(ctx context.Context, zipcode string) (*http.Response, error)
}

type Handler struct {
	client WeatherClient
}

type zipcodeRequest struct {
	CEP json.RawMessage `json:"cep"`
}

func NewHandler(client WeatherClient) *Handler {
	return &Handler{client: client}
}

func NewMux(handler *Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("POST /", handler)
	return mux
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var payload zipcodeRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	var zipcode string
	if err := json.Unmarshal(payload.CEP, &zipcode); err != nil || !cep.Valid(zipcode) {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	resp, err := h.client.GetWeather(r.Context(), zipcode)
	if err != nil {
		http.Error(w, "internal error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if contentType := resp.Header.Get("Content-Type"); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

type HTTPClient struct {
	BaseURL string
	Client  *http.Client
}

func NewHTTPClient(baseURL string, client *http.Client) *HTTPClient {
	if client == nil {
		client = http.DefaultClient
	}
	return &HTTPClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Client:  client,
	}
}

func (c *HTTPClient) GetWeather(ctx context.Context, zipcode string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/"+zipcode, nil)
	if err != nil {
		return nil, err
	}
	return c.Client.Do(req)
}
