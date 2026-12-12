package main

import "testing"

func TestCorners(t *testing.T) {
	for _, c := range []struct {
		x, y int32
		want string
	}{{0, 0, "tl"}, {1919, 0, "tr"}, {0, 1079, "bl"}, {1919, 1079, "br"}, {2, 2, "tl"}, {960, 0, ""}, {0, 500, ""}, {10, 10, ""}} {
		if got := cornerAt(c.x, c.y, 0, 0, 1920, 1080); got != c.want {
			t.Errorf("cornerAt(%d,%d) = %q, want %q", c.x, c.y, got, c.want)
		}
	}
	// a second screen on the left: negative coordinates
	if cornerAt(-1920, 0, -1920, 0, 0, 1080) != "tl" {
		t.Error("negative coordinates")
	}
}

func TestWallForHour(t *testing.T) {
	want := map[int]string{0: "naktis", 4: "naktis", 5: "rukas", 8: "rukas", 9: "baltija", 16: "baltija", 17: "gintaras", 20: "gintaras", 21: "naktis", 23: "naktis"}
	for h, w := range want {
		if got := wallForHour(h); got != w {
			t.Errorf("wallForHour(%d) = %q, want %q", h, got, w)
		}
	}
}

func TestWeather(t *testing.T) {
	cfg.Language = "en"
	sample := `{"current":{"temperature_2m":-3.4,"weather_code":71,"is_day":1},
	  "daily":{"time":["2026-12-12","2026-12-13"],"weather_code":[71,0],"temperature_2m_max":[-1.2,0.5],"temperature_2m_min":[-6,-8.3]}}`
	w, err := parseForecast([]byte(sample), "Vilnius")
	if err != nil || !w.OK || w.Temp != -3.4 || w.Icon != "🌨️" || w.Text != "Snow" || len(w.Days) != 2 || w.Days[1].Icon != "☀️" || w.Days[1].Min != -8.3 {
		t.Errorf("parseForecast = %+v %v", w, err)
	}
	cfg.Language = "lt"
	if _, txt := weatherText(3, true); txt != "Debesuota" {
		t.Error(txt)
	}
	if _, err := parseForecast([]byte(`{}`), "x"); err == nil {
		t.Error("empty answer should fail")
	}
	p := parsePlaces([]byte(`{"results":[{"name":"Kaunas","country":"Lietuva","admin1":"Kauno apskritis","latitude":54.9,"longitude":23.9}]}`))
	if len(p) != 1 || p[0].Name != "Kaunas" || p[0].Lat != 54.9 {
		t.Errorf("parsePlaces = %+v", p)
	}
	if len(parsePlaces([]byte(`{}`))) != 0 {
		t.Error("no results")
	}
}
