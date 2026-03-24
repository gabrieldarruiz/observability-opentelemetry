package servicea

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"observability-opentelemetry/internal/common"
)

type Handler struct {
	client      *http.Client
	serviceBURL string
}

func NewHandler(client *http.Client, serviceBURL string) *Handler {
	return &Handler{
		client:      client,
		serviceBURL: serviceBURL,
	}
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

	body, err := json.Marshal(request)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	outboundRequest, err := http.NewRequestWithContext(r.Context(), http.MethodPost, h.serviceBURL, bytes.NewReader(body))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	outboundRequest.Header.Set("Content-Type", "application/json")

	response, err := h.client.Do(outboundRequest)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	defer response.Body.Close()

	if contentType := response.Header.Get("Content-Type"); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}

	w.WriteHeader(response.StatusCode)
	_, _ = io.Copy(w, response.Body)
}
