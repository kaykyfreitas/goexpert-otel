package serviceb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type WeatherFinder interface {
	CurrentTempC(ctx context.Context, city string) (float64, error)
}

type WeatherAPI struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

type weatherAPIResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

func NewWeatherAPI(apiKey string, client *http.Client) *WeatherAPI {
	if client == nil {
		client = http.DefaultClient
	}
	return &WeatherAPI{
		BaseURL: "https://api.weatherapi.com/v1",
		APIKey:  apiKey,
		Client:  client,
	}
}

func (w *WeatherAPI) CurrentTempC(ctx context.Context, city string) (float64, error) {
	endpoint, err := url.Parse(strings.TrimRight(w.BaseURL, "/") + "/current.json")
	if err != nil {
		return 0, err
	}

	query := endpoint.Query()
	query.Set("key", w.APIKey)
	query.Set("q", city)
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return 0, err
	}

	resp, err := w.Client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("weatherapi: unexpected status %d", resp.StatusCode)
	}

	var payload weatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return 0, err
	}

	return payload.Current.TempC, nil
}
