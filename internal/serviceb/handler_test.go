package serviceb_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"observability-opentelemetry/internal/serviceb"
)

func TestHandlerReturnsWeather(t *testing.T) {
	viaCEP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"localidade":"Vitoria","estado":"Espirito Santo"}`))
	}))
	defer viaCEP.Close()

	geocoding := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[{"latitude":-20.31944,"longitude":-40.33778,"admin1":"Espirito Santo"}]}`))
	}))
	defer geocoding.Close()

	weather := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"current":{"temperature_2m":28.5}}`))
	}))
	defer weather.Close()

	service := serviceb.NewService(&http.Client{}, viaCEP.URL, geocoding.URL, weather.URL)
	handler := serviceb.NewHandler(service)

	request := httptest.NewRequest(http.MethodPost, "/weather", strings.NewReader(`{"cep":"29902555"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.Routes().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	body := strings.TrimSpace(recorder.Body.String())
	expected := `{"city":"Vitoria","temp_C":28.5,"temp_F":83.3,"temp_K":301.5}`
	if body != expected {
		t.Fatalf("expected body %s, got %s", expected, body)
	}
}

func TestHandlerReturns404WhenZipcodeIsNotFound(t *testing.T) {
	viaCEP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"erro":"true"}`))
	}))
	defer viaCEP.Close()

	service := serviceb.NewService(&http.Client{}, viaCEP.URL, "http://example.com", "http://example.com")
	handler := serviceb.NewHandler(service)

	request := httptest.NewRequest(http.MethodPost, "/weather", strings.NewReader(`{"cep":"99999999"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.Routes().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recorder.Code)
	}

	if strings.TrimSpace(recorder.Body.String()) != "can not find zipcode" {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}

func TestHandlerReturns422ForInvalidZipcode(t *testing.T) {
	service := serviceb.NewService(&http.Client{}, "http://example.com", "http://example.com", "http://example.com")
	handler := serviceb.NewHandler(service)

	request := httptest.NewRequest(http.MethodPost, "/weather", strings.NewReader(`{"cep":"123"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.Routes().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status 422, got %d", recorder.Code)
	}

	if strings.TrimSpace(recorder.Body.String()) != "invalid zipcode" {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}
