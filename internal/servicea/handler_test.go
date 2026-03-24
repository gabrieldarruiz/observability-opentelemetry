package servicea_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"observability-opentelemetry/internal/servicea"
)

func TestHandlerForwardsRequestToServiceB(t *testing.T) {
	serviceB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/weather" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"city":"Vitoria","temp_C":30.1,"temp_F":86.18,"temp_K":303.1}`))
	}))
	defer serviceB.Close()

	handler := servicea.NewHandler(&http.Client{}, serviceB.URL+"/weather")

	request := httptest.NewRequest(http.MethodPost, "/weather", strings.NewReader(`{"cep":"29902555"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.Routes().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	body := strings.TrimSpace(recorder.Body.String())
	expected := `{"city":"Vitoria","temp_C":30.1,"temp_F":86.18,"temp_K":303.1}`
	if body != expected {
		t.Fatalf("expected body %s, got %s", expected, body)
	}
}

func TestHandlerReturns422ForInvalidZipcode(t *testing.T) {
	handler := servicea.NewHandler(&http.Client{}, "http://service-b/weather")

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
