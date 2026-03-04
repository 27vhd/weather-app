package main

import (
	"fmt"
	"log"
	"net/http"
	"weather-app/internal/config"
	"weather-app/internal/handler"
	"weather-app/internal/service"
)

func main() {
	// Configure the server
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}

	// Create a new weather client
	client := service.NewWeatherClient(cfg.APIKey)

	// Create a new weather handler
	h := handler.NewWeatherHandler(client)

	// Define routes
	http.HandleFunc("/weather", h.GetWeather)

	// Start the server
	fmt.Printf("Server is running on port %s\n", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, nil))
}
