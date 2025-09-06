package main

import (
	"fmt"
	weather "go-first-cli-tool/internal"
	"os"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not loaded, relying on environment variables")
	}

	// Check arguments
	if len(os.Args) < 2 {
		fmt.Println("Usage: go-first-cli-tool <location>")
		os.Exit(1)
	}

	location := os.Args[1]

	// Fetch weather
	weatherData, err := weather.GetLocationWeather(location)
	if err != nil {
		fmt.Printf("Error fetching weather: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(weatherData)
}
