package main

import "testing"

func TestUnits(t *testing.T) {
	cfg.Language = "lt"
	cases := map[string]string{
		"10 km in mi":     "6,21 mi",
		"10 mi į km":      "16,09 km",
		"30 c to f":       "86 °F",
		"-40 f c":         "-40 °C",
		"0 c in k":        "273,15 K",
		"5 kg to lb":      "11,02 lb",
		"100 km/h in mph": "62,14 mph",
		"2 l in ml":       "2000 ml",
		"1 gb in mb":      "1000 MB",
		"90 min in h":     "1,5 h",
		"2,5 m in cm":     "250 cm",
		"12 fl oz in ml":  "354,88 ml",
		"6 ft to m":       "1,83 m",
		"1 ha in m2":      "10000 m²",
		"0.5 in to mm":    "12,7 mm",
	}
	for in, want := range cases {
		got, _, ok := convertUnits(in)
		if !ok || got != want {
			t.Errorf("convertUnits(%q) = %q %v, want %q", in, got, ok, want)
		}
	}
	for _, bad := range []string{"10 km", "km in mi", "10 kg in km", "hello", "2+2", "10 km in km", "5 apples to pears"} {
		if got, _, ok := convertUnits(bad); ok {
			t.Errorf("convertUnits(%q) should fail, got %q", bad, got)
		}
	}
	cfg.Language = "en"
	if got, _, _ := convertUnits("10 km in mi"); got != "6.21 mi" {
		t.Errorf("English number: %q", got)
	}
	cfg.Language = "lt"
}
