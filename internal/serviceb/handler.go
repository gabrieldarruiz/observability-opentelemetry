package serviceb

import (
	"encoding/json"
	"errors"
	"net/http"

	"observability-opentelemetry/internal/common"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.health)
	mux.HandleFunc("/weather", h.weather)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (h *Handler) weather(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var request common.ZipcodeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || !common.IsValidCEP(request.CEP) {
		http.Error(w, common.ErrInvalidZipcode.Error(), http.StatusUnprocessableEntity)
		return
	}

	response, err := h.service.GetWeather(r.Context(), request.CEP)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrInvalidZipcode):
			http.Error(w, common.ErrInvalidZipcode.Error(), http.StatusUnprocessableEntity)
		case errors.Is(err, common.ErrZipcodeNotFound):
			http.Error(w, common.ErrZipcodeNotFound.Error(), http.StatusNotFound)
		default:
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}
