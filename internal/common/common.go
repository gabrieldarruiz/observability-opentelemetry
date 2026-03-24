package common

import (
	"errors"
	"os"
	"strings"
)

var (
	ErrInvalidZipcode  = errors.New("invalid zipcode")
	ErrZipcodeNotFound = errors.New("can not find zipcode")
)

type ZipcodeRequest struct {
	CEP string `json:"cep"`
}

type WeatherResponse struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

func IsValidCEP(cep string) bool {
	if len(cep) != 8 {
		return false
	}

	for _, char := range cep {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}

func GetEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
