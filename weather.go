package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Weather in the menu bar, from Open-Meteo (free, no account or key needed).

type WeatherDay struct {
	Date string  `json:"date"` // 2026-12-12
	Code int     `json:"code"`
	Max  float64 `json:"max"`
	Min  float64 `json:"min"`
	Icon string  `json:"icon"`
	Text string  `json:"text"`
}

type Weather struct {
	OK      bool         `json:"ok"`
	City    string       `json:"city"`
	Temp    float64      `json:"temp"`
	Code    int          `json:"code"`
	Day     bool         `json:"day"`
	Icon    string       `json:"icon"`
	Text    string       `json:"text"`
	Days    []WeatherDay `json:"days"`
	Updated int64        `json:"updated"` // ms
}

type WeatherPlace struct {
	Name    string  `json:"name"`
	Country string  `json:"country"`
	Admin   string  `json:"admin"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

var (
	weatherMu  sync.Mutex
	weatherNow Weather
	httpc      = &http.Client{Timeout: 12 * time.Second}
	// onWeather tells the pages (set by the Windows part)
	onWeather = func(Weather) {}
)

// weatherText gives an emoji and words for a WMO weather code.
func weatherText(code int, day bool) (string, string) {
	en := uiEnglish()
	pick := func(lt, e string) string {
		if en {
			return e
		}
		return lt
	}
	switch {
	case code == 0:
		if day {
			return "☀️", pick("Giedra", "Clear")
		}
		return "🌙", pick("Giedra", "Clear")
	case code == 1 || code == 2:
		if day {
			return "🌤️", pick("Mažai debesuota", "Partly cloudy")
		}
		return "☁️", pick("Mažai debesuota", "Partly cloudy")
	case code == 3:
		return "☁️", pick("Debesuota", "Cloudy")
	case code == 45 || code == 48:
		return "🌫️", pick("Rūkas", "Fog")
	case code >= 51 && code <= 57:
		return "🌦️", pick("Dulksna", "Drizzle")
	case code >= 61 && code <= 67, code >= 80 && code <= 82:
		return "🌧️", pick("Lietus", "Rain")
	case code >= 71 && code <= 77, code == 85 || code == 86:
		return "🌨️", pick("Sniegas", "Snow")
	case code >= 95:
		return "⛈️", pick("Perkūnija", "Thunderstorm")
	}
	return "🌡️", ""
}

// parseForecast reads Open-Meteo's forecast answer.
func parseForecast(b []byte, city string) (Weather, error) {
	var r struct {
		Current struct {
			Temp  float64 `json:"temperature_2m"`
			Code  int     `json:"weather_code"`
			IsDay int     `json:"is_day"`
		} `json:"current"`
		Daily struct {
			Time []string  `json:"time"`
			Code []int     `json:"weather_code"`
			Max  []float64 `json:"temperature_2m_max"`
			Min  []float64 `json:"temperature_2m_min"`
		} `json:"daily"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return Weather{}, err
	}
	if len(r.Daily.Time) == 0 {
		return Weather{}, fmt.Errorf("no forecast")
	}
	w := Weather{OK: true, City: city, Temp: r.Current.Temp, Code: r.Current.Code, Day: r.Current.IsDay == 1, Updated: time.Now().UnixMilli()}
	w.Icon, w.Text = weatherText(w.Code, w.Day)
	for i, d := range r.Daily.Time {
		if i >= len(r.Daily.Code) || i >= len(r.Daily.Max) || i >= len(r.Daily.Min) {
			break
		}
		wd := WeatherDay{Date: d, Code: r.Daily.Code[i], Max: r.Daily.Max[i], Min: r.Daily.Min[i]}
		wd.Icon, wd.Text = weatherText(wd.Code, true)
		w.Days = append(w.Days, wd)
	}
	return w, nil
}

func refreshWeather() {
	c := getConfig()
	if !c.WeatherOn || (c.WeatherLat == 0 && c.WeatherLon == 0) {
		return
	}
	u := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,weather_code,is_day"+
		"&daily=weather_code,temperature_2m_max,temperature_2m_min&timezone=auto&forecast_days=5", c.WeatherLat, c.WeatherLon)
	resp, err := httpc.Get(u)
	if err != nil {
		log.Println("weather:", err)
		return
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	w, err := parseForecast(b, c.WeatherCity)
	if err != nil {
		log.Println("weather:", err)
		return
	}
	weatherMu.Lock()
	weatherNow = w
	weatherMu.Unlock()
	onWeather(w)
}

func getWeather() Weather {
	weatherMu.Lock()
	defer weatherMu.Unlock()
	return weatherNow
}

func weatherLoop() {
	for {
		refreshWeather()
		time.Sleep(30 * time.Minute)
	}
}

// parsePlaces reads Open-Meteo's place search answer.
func parsePlaces(b []byte) []WeatherPlace {
	var r struct {
		Results []struct {
			Name    string  `json:"name"`
			Country string  `json:"country"`
			Admin1  string  `json:"admin1"`
			Lat     float64 `json:"latitude"`
			Lon     float64 `json:"longitude"`
		} `json:"results"`
	}
	json.Unmarshal(b, &r)
	out := []WeatherPlace{}
	for _, x := range r.Results {
		out = append(out, WeatherPlace{x.Name, x.Country, x.Admin1, x.Lat, x.Lon})
	}
	return out
}

// findPlaces looks up a town for the weather setting.
func findPlaces(q string) []WeatherPlace {
	lang := "lt"
	if uiEnglish() {
		lang = "en"
	}
	resp, err := httpc.Get("https://geocoding-api.open-meteo.com/v1/search?count=6&format=json&language=" + lang + "&name=" + url.QueryEscape(q))
	if err != nil {
		return []WeatherPlace{}
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return parsePlaces(b)
}
