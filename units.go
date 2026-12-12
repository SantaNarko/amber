package main

import (
	"math"
	"strconv"
	"strings"
)

// Unit conversion for Search: "10 km in mi", "30 c to f", "5 kg į lb", "100 km/h mph".

type unit struct {
	kind  string  // length, mass, temp, volume, speed, data, time, area
	scale float64 // value in the base unit (m, kg, l, m/s, B, s, m²); temperatures use toBase/fromBase
	name  string  // how it is written in the answer
}

var units = map[string]unit{}

func addUnit(kind string, scale float64, name string, aliases ...string) {
	for _, a := range append([]string{name}, aliases...) {
		units[a] = unit{kind, scale, name}
	}
}

func init() {
	addUnit("length", 0.001, "mm")
	addUnit("length", 0.01, "cm")
	addUnit("length", 1, "m", "metrai", "metras", "meter", "meters", "metre", "metres")
	addUnit("length", 1000, "km", "kilometrai", "kilometers", "kilometres")
	addUnit("length", 0.0254, "in", "inch", "inches", "coliai", "colis", "colių", "\"")
	addUnit("length", 0.3048, "ft", "foot", "feet", "pėdos", "pėda", "pėdų")
	addUnit("length", 0.9144, "yd", "yard", "yards", "jardai")
	addUnit("length", 1609.344, "mi", "mile", "miles", "mylios", "mylia", "mylių")
	addUnit("length", 1852, "nmi", "jūrmylės", "jūrmylė")
	addUnit("mass", 0.001, "g", "gramai", "grams", "gram")
	addUnit("mass", 1, "kg", "kilogramai", "kilograms", "kilo", "kilos")
	addUnit("mass", 1000, "t", "tonos", "tona", "tonnes", "tonne")
	addUnit("mass", 0.45359237, "lb", "lbs", "pound", "pounds", "svarai", "svaras")
	addUnit("mass", 0.028349523125, "oz", "ounce", "ounces", "uncijos")
	addUnit("mass", 6.35029318, "st", "stone")
	addUnit("temp", 0, "°C", "c", "°c", "celsius", "laipsniai")
	addUnit("temp", 0, "°F", "f", "°f", "fahrenheit", "farenheitas")
	addUnit("temp", 0, "K", "k", "kelvin", "kelvinai")
	addUnit("volume", 0.001, "ml", "mililitrai")
	addUnit("volume", 1, "l", "litrai", "litras", "liter", "liters", "litre", "litres")
	addUnit("volume", 3.785411784, "gal", "gallon", "gallons", "galonai")
	addUnit("volume", 0.2365882365, "cup", "cups", "puodeliai")
	addUnit("volume", 0.0295735295625, "fl oz", "floz")
	addUnit("speed", 1, "m/s", "mps")
	addUnit("speed", 1/3.6, "km/h", "kmh", "kph")
	addUnit("speed", 0.44704, "mph")
	addUnit("speed", 0.514444, "kn", "knots", "mazgai")
	addUnit("data", 1, "B", "b", "baitai", "bytes")
	addUnit("data", 1e3, "KB", "kb")
	addUnit("data", 1e6, "MB", "mb")
	addUnit("data", 1e9, "GB", "gb")
	addUnit("data", 1e12, "TB", "tb")
	addUnit("data", 1024, "KiB", "kib")
	addUnit("data", 1048576, "MiB", "mib")
	addUnit("data", 1073741824, "GiB", "gib")
	addUnit("time", 1, "s", "sec", "seconds", "sekundės", "sek")
	addUnit("time", 60, "min", "minutes", "minutės", "minučių")
	addUnit("time", 3600, "h", "val", "hours", "hour", "valandos", "valandų")
	addUnit("time", 86400, "d", "days", "day", "dienos", "dienų", "paros")
	addUnit("time", 604800, "wk", "weeks", "savaitės", "sav")
	addUnit("area", 1, "m²", "m2", "kv. m")
	addUnit("area", 10000, "ha", "hektarai")
	addUnit("area", 1e6, "km²", "km2")
	addUnit("area", 4046.8564224, "ac", "acre", "acres", "akrai")
	addUnit("area", 0.09290304, "ft²", "ft2", "sq ft")
}

func toBase(u unit, v float64) float64 {
	switch u.name {
	case "°C":
		return v
	case "°F":
		return (v - 32) * 5 / 9
	case "K":
		return v - 273.15
	}
	return v * u.scale
}

func fromBase(u unit, v float64) float64 {
	switch u.name {
	case "°C":
		return v
	case "°F":
		return v*9/5 + 32
	case "K":
		return v + 273.15
	}
	return v / u.scale
}

// convertUnits understands "<number> <unit> [in|to|į|i|->|=] <unit>".
// It returns the answer ("16,09 km") and the question in tidy form ("10 mi =").
func convertUnits(q string) (string, string, bool) {
	s := strings.ToLower(strings.TrimSpace(q))
	s = strings.ReplaceAll(s, "→", " ")
	s = strings.ReplaceAll(s, "->", " ")
	s = strings.ReplaceAll(s, "=", " ")
	// the number at the start
	i := 0
	for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.' || s[i] == ',' || (i == 0 && (s[i] == '-' || s[i] == '+'))) {
		i++
	}
	if i == 0 {
		return "", "", false
	}
	v, err := strconv.ParseFloat(strings.ReplaceAll(s[:i], ",", "."), 64)
	if err != nil {
		return "", "", false
	}
	words := strings.Fields(s[i:])
	if len(words) < 2 {
		return "", "", false
	}
	join := func(w string) bool { return w == "in" || w == "to" || w == "į" || w == "i" || w == "into" }
	// units may be two words ("fl oz", "sq ft"), and "in" is also inches: try every split,
	// with and without a joining word in the middle
	for k := 1; k < len(words); k++ {
		from, ok1 := units[strings.Join(words[:k], " ")]
		if !ok1 {
			continue
		}
		rest := words[k:]
		to, ok2 := units[strings.Join(rest, " ")]
		if (!ok2 || to.kind != from.kind) && len(rest) > 1 && join(rest[0]) {
			to, ok2 = units[strings.Join(rest[1:], " ")]
		}
		if !ok2 || from.kind != to.kind || from.name == to.name {
			continue
		}
		r := fromBase(to, toBase(from, v))
		if math.IsNaN(r) || math.IsInf(r, 0) {
			return "", "", false
		}
		return fmtUnitNumber(r) + " " + to.name, fmtUnitNumber(v) + " " + from.name + " =", true
	}
	return "", "", false
}

// fmtUnitNumber rounds to a sensible number of digits.
func fmtUnitNumber(v float64) string {
	a := math.Abs(v)
	var r float64
	switch {
	case a == 0:
		r = 0
	case a >= 1000:
		r = math.Round(v*10) / 10
	case a >= 1:
		r = math.Round(v*100) / 100
	default:
		p := math.Pow(10, 3-math.Ceil(math.Log10(a)))
		r = math.Round(v*p) / p
	}
	return fmtNumber(r)
}
