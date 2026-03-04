package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"weather-app/internal/model"
)

type Client interface {
	GetWeather(city string) (*model.WeatherResponse, error)
}

type WeatherClient struct {
	apiKey     string
	baseUrl    string
	httpClient *http.Client
}

func NewWeatherClient(apiKey string) *WeatherClient {
	return &WeatherClient{
		apiKey:     apiKey,
		baseUrl:    "https://api.weatherapi.com/v1",
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *WeatherClient) GetWeather(city string) (*model.WeatherResponse, error) {
	resp, err := c.httpClient.Get(fmt.Sprintf("%s/current.json?key=%s&q=%s", c.baseUrl, c.apiKey, city))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var weatherResponse model.WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&weatherResponse); err != nil {
		return nil, err
	}

	return &weatherResponse, nil
}
