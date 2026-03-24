package serviceb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"

	"observability-opentelemetry/internal/common"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type Service struct {
	client           *http.Client
	viaCEPBaseURL    string
	geocodingBaseURL string
	weatherBaseURL   string
}

type viaCEPResponse struct {
	Localidade string          `json:"localidade"`
	Estado     string          `json:"estado"`
	UF         string          `json:"uf"`
	Erro       json.RawMessage `json:"erro"`
}

type geocodingResponse struct {
	Results []geocodingResult `json:"results"`
}

type geocodingResult struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Admin1    string  `json:"admin1"`
}

type weatherResponse struct {
	Current currentWeather `json:"current"`
}

type currentWeather struct {
	Temperature float64 `json:"temperature_2m"`
}

func NewService(client *http.Client, viaCEPBaseURL, geocodingBaseURL, weatherBaseURL string) *Service {
	return &Service{
		client:           client,
		viaCEPBaseURL:    strings.TrimRight(viaCEPBaseURL, "/"),
		geocodingBaseURL: strings.TrimRight(geocodingBaseURL, "/"),
		weatherBaseURL:   strings.TrimRight(weatherBaseURL, "/"),
	}
}

func (s *Service) GetWeather(ctx context.Context, cep string) (common.WeatherResponse, error) {
	if !common.IsValidCEP(cep) {
		return common.WeatherResponse{}, common.ErrInvalidZipcode
	}

	tracer := otel.Tracer("service-b")

	zipCtx, zipSpan := tracer.Start(ctx, "lookup_zipcode")
	city, state, err := s.fetchLocation(zipCtx, cep)
	if err != nil {
		zipSpan.End()
		return common.WeatherResponse{}, err
	}
	zipSpan.SetAttributes(attribute.String("city", city))
	zipSpan.End()

	weatherCtx, weatherSpan := tracer.Start(ctx, "lookup_temperature")
	latitude, longitude, err := s.fetchCoordinates(weatherCtx, city, state)
	if err != nil {
		weatherSpan.End()
		return common.WeatherResponse{}, err
	}

	celsius, err := s.fetchTemperature(weatherCtx, latitude, longitude)
	if err != nil {
		weatherSpan.End()
		return common.WeatherResponse{}, err
	}
	weatherSpan.End()

	celsius = round(celsius)

	return common.WeatherResponse{
		City:  city,
		TempC: celsius,
		TempF: round(celsius*1.8 + 32),
		TempK: round(celsius + 273),
	}, nil
}

func (s *Service) fetchLocation(ctx context.Context, cep string) (string, string, error) {
	endpoint := fmt.Sprintf("%s/ws/%s/json/", s.viaCEPBaseURL, cep)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", "", err
	}

	response, err := s.client.Do(request)
	if err != nil {
		return "", "", err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", "", common.ErrZipcodeNotFound
	}

	var data viaCEPResponse
	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return "", "", err
	}

	if hasZipcodeError(data.Erro) || strings.TrimSpace(data.Localidade) == "" {
		return "", "", common.ErrZipcodeNotFound
	}

	state := strings.TrimSpace(data.Estado)
	if state == "" {
		state = strings.TrimSpace(data.UF)
	}

	return strings.TrimSpace(data.Localidade), state, nil
}

func (s *Service) fetchCoordinates(ctx context.Context, city, state string) (float64, float64, error) {
	values := url.Values{}
	values.Set("name", city)
	values.Set("count", "10")
	values.Set("language", "pt")
	values.Set("countryCode", "BR")

	endpoint := s.geocodingBaseURL + "/v1/search?" + values.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, 0, err
	}

	response, err := s.client.Do(request)
	if err != nil {
		return 0, 0, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return 0, 0, errors.New("can not get coordinates")
	}

	var data geocodingResponse
	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return 0, 0, err
	}

	if len(data.Results) == 0 {
		return 0, 0, errors.New("can not get coordinates")
	}

	for _, result := range data.Results {
		if strings.EqualFold(strings.TrimSpace(result.Admin1), strings.TrimSpace(state)) {
			return result.Latitude, result.Longitude, nil
		}
	}

	return data.Results[0].Latitude, data.Results[0].Longitude, nil
}

func (s *Service) fetchTemperature(ctx context.Context, latitude, longitude float64) (float64, error) {
	values := url.Values{}
	values.Set("latitude", fmt.Sprintf("%.6f", latitude))
	values.Set("longitude", fmt.Sprintf("%.6f", longitude))
	values.Set("current", "temperature_2m")

	endpoint := s.weatherBaseURL + "/v1/forecast?" + values.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, err
	}

	response, err := s.client.Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return 0, errors.New("can not get weather")
	}

	var data weatherResponse
	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return 0, err
	}

	return data.Current.Temperature, nil
}

func hasZipcodeError(value json.RawMessage) bool {
	raw := strings.TrimSpace(string(value))
	return raw == "true" || raw == `"true"`
}

func round(value float64) float64 {
	return math.Round(value*100) / 100
}
