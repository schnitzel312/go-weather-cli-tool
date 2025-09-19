package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// Weather struct with exported fields
type Weather struct {
	Location    string
	Temperature float64
	Condition   string
	Humidity    float64
	Wind        float64
}

// String method to format weather output
func (w Weather) String() string {
	return fmt.Sprintf(
		`Weather in %s
--------------------------------
Temperature:  %.2f°C
Condition:    %s
Humidity:     %.2f%%
Wind:         %.2f km/h`,
		w.Location,
		w.Temperature,
		w.Condition,
		w.Humidity,
		w.Wind,
	)
}

// API response struct
type apiResponse struct {
	Location struct {
		Name    string `json:"name"`
		Country string `json:"country"`
	} `json:"location"`
	Current struct {
		TempC    float64 `json:"temp_c"`
		Condition struct {
			Text string `json:"text"`
		} `json:"condition"`
		Humidity float64 `json:"humidity"`
		WindKph  float64 `json:"wind_kph"`
	} `json:"current"`
}

// GetLocationWeather fetches weather data from WeatherAPI
func GetLocationWeather(location string) (Weather, error) {
	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		return Weather{}, fmt.Errorf("WEATHER_API_KEY is not set")
	}

	url := fmt.Sprintf("http://api.weatherapi.com/v1/current.json?key=%s&q=%s", apiKey, location)

	client := http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return Weather{}, fmt.Errorf("failed to request API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Weather{}, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	var data apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return Weather{}, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return Weather{
		Location:    fmt.Sprintf("%s, %s", data.Location.Name, data.Location.Country),
		Temperature: data.Current.TempC,
		Condition:   data.Current.Condition.Text,
		Humidity:    data.Current.Humidity,
		Wind:        data.Current.WindKph,
	}, nil
}
