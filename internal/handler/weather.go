package handler

import (
	"encoding/json"
	"net/http"
	"weather-app/internal/service"
)

type WeatherHandler struct {
	client service.Client
}

func NewWeatherHandler(client service.Client) *WeatherHandler {
	return &WeatherHandler{client: client}
}

func (h *WeatherHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	city := r.URL.Query().Get("city")

	resp, err := h.client.GetWeather(city)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
