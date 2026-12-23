package serviceb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

var ErrZipcodeNotFound = errors.New("can not find zipcode")

type LocationFinder interface {
	FindCity(ctx context.Context, zipcode string) (string, error)
}

type ViaCEP struct {
	BaseURL string
	Client  *http.Client
}

type viaCEPResponse struct {
	Localidade string          `json:"localidade"`
	Erro       json.RawMessage `json:"erro"`
}

func NewViaCEP(client *http.Client) *ViaCEP {
	if client == nil {
		client = http.DefaultClient
	}
	return &ViaCEP{
		BaseURL: "https://viacep.com.br/ws",
		Client:  client,
	}
}

func (v *ViaCEP) FindCity(ctx context.Context, zipcode string) (string, error) {
	url := fmt.Sprintf("%s/%s/json/", strings.TrimRight(v.BaseURL, "/"), zipcode)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	resp, err := v.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("viacep: unexpected status %d", resp.StatusCode)
	}

	var payload viaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", err
	}

	if payload.notFound() {
		return "", ErrZipcodeNotFound
	}

	city := strings.TrimSpace(payload.Localidade)
	if city == "" {
		return "", ErrZipcodeNotFound
	}
	return city, nil
}

func (r viaCEPResponse) notFound() bool {
	if len(r.Erro) == 0 {
		return false
	}

	var flag bool
	if err := json.Unmarshal(r.Erro, &flag); err == nil {
		return flag
	}

	var text string
	if err := json.Unmarshal(r.Erro, &text); err == nil {
		return strings.EqualFold(text, "true")
	}

	return false
}
