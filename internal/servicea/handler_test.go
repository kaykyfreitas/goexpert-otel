package servicea

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubClient struct {
	resp *http.Response
	err  error
	cep  string
}

func (s *stubClient) GetWeather(_ context.Context, zipcode string) (*http.Response, error) {
	s.cep = zipcode
	return s.resp, s.err
}

func TestHandlerForwardsValidZipcode(t *testing.T) {
	t.Parallel()

	client := &stubClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewBufferString(`{"city":"São Paulo"}`)),
		},
	}
	handler := NewHandler(client)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"cep":"29902555"}`))
	rec := httptest.NewRecorder()
	NewMux(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if client.cep != "29902555" {
		t.Fatalf("forwarded cep = %q", client.cep)
	}
	if rec.Body.String() != `{"city":"São Paulo"}` {
		t.Fatalf("body = %q", rec.Body.String())
	}
}

func TestHandlerInvalidZipcode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "short", body: `{"cep":"123"}`},
		{name: "number", body: `{"cep":29902555}`},
		{name: "invalid json", body: `{`},
		{name: "missing field", body: `{}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handler := NewHandler(&stubClient{})
			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()
			NewMux(handler).ServeHTTP(rec, req)

			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
			}
			if got := rec.Body.String(); got != "invalid zipcode\n" {
				t.Fatalf("body = %q, want invalid zipcode", got)
			}
		})
	}
}

func TestHandlerForwardsNotFound(t *testing.T) {
	t.Parallel()

	client := &stubClient{
		resp: &http.Response{
			StatusCode: http.StatusNotFound,
			Header:     make(http.Header),
			Body:       io.NopCloser(bytes.NewBufferString("can not find zipcode\n")),
		},
	}
	handler := NewHandler(client)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"cep":"00000000"}`))
	rec := httptest.NewRecorder()
	NewMux(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHTTPClientGetWeather(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/29902555" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"city": "São Paulo"})
	}))
	t.Cleanup(server.Close)

	client := NewHTTPClient(server.URL, server.Client())
	resp, err := client.GetWeather(context.Background(), "29902555")
	if err != nil {
		t.Fatalf("GetWeather: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}
