package main

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// calc evaluates a small arithmetic expression for Paieška:
// + - * / ^ %, parentheses, sqrt, sin, cos, tan, ln, log, abs, pi, e.
func calc(s string) (float64, bool) {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "="))
	if s == "" {
		return 0, false
	}
	s = strings.NewReplacer(",", ".", "×", "*", "÷", "/", "−", "-", "x", "*").Replace(strings.ToLower(s))
	// must contain an operator or a function, otherwise "42" is not a sum
	hasOp := false
	for i, r := range s {
		if strings.ContainsRune("+*/^%()", r) || (r == '-' && i > 0) {
			hasOp = true
		}
		if unicode.IsLetter(r) {
			hasOp = true
		}
	}
	if !hasOp {
		return 0, false
	}
	p := &parser{s: s}
	v, err := p.expr()
	if err != nil {
		return 0, false
	}
	p.skip()
	if p.i != len(p.s) || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

type parser struct {
	s string
	i int
}

func (p *parser) skip() {
	for p.i < len(p.s) && p.s[p.i] == ' ' {
		p.i++
	}
}

func (p *parser) peek() byte {
	p.skip()
	if p.i < len(p.s) {
		return p.s[p.i]
	}
	return 0
}

func (p *parser) expr() (float64, error) {
	v, err := p.term()
	if err != nil {
		return 0, err
	}
	for {
		switch p.peek() {
		case '+':
			p.i++
			r, err := p.term()
			if err != nil {
				return 0, err
			}
			v += r
		case '-':
			p.i++
			r, err := p.term()
			if err != nil {
				return 0, err
			}
			v -= r
		default:
			return v, nil
		}
	}
}

func (p *parser) term() (float64, error) {
	v, err := p.power()
	if err != nil {
		return 0, err
	}
	for {
		switch p.peek() {
		case '*':
			p.i++
			r, err := p.power()
			if err != nil {
				return 0, err
			}
			v *= r
		case '/':
			p.i++
			r, err := p.power()
			if err != nil {
				return 0, err
			}
			if r == 0 {
				return 0, errors.New("div0")
			}
			v /= r
		case '%':
			p.i++
			// "50%" alone means 0.5; "7 % 3" is the remainder
			save := p.i
			r, err := p.power()
			if err != nil {
				p.i = save
				v /= 100
				continue
			}
			if r == 0 {
				return 0, errors.New("div0")
			}
			v = math.Mod(v, r)
		default:
			return v, nil
		}
	}
}

func (p *parser) power() (float64, error) {
	v, err := p.unary()
	if err != nil {
		return 0, err
	}
	if p.peek() == '^' {
		p.i++
		r, err := p.power()
		if err != nil {
			return 0, err
		}
		return math.Pow(v, r), nil
	}
	return v, nil
}

func (p *parser) unary() (float64, error) {
	switch p.peek() {
	case '-':
		p.i++
		v, err := p.unary()
		return -v, err
	case '+':
		p.i++
		return p.unary()
	}
	return p.atom()
}

var funcs = map[string]func(float64) float64{
	"sqrt": math.Sqrt, "sin": func(x float64) float64 { return math.Sin(x * math.Pi / 180) },
	"cos": func(x float64) float64 { return math.Cos(x * math.Pi / 180) },
	"tan": func(x float64) float64 { return math.Tan(x * math.Pi / 180) },
	"ln":  math.Log, "log": math.Log10, "abs": math.Abs,
}

func (p *parser) atom() (float64, error) {
	c := p.peek()
	if c == '(' {
		p.i++
		v, err := p.expr()
		if err != nil {
			return 0, err
		}
		if p.peek() != ')' {
			return 0, errors.New("paren")
		}
		p.i++
		return v, nil
	}
	if c >= 'a' && c <= 'z' {
		st := p.i
		for p.i < len(p.s) && p.s[p.i] >= 'a' && p.s[p.i] <= 'z' {
			p.i++
		}
		name := p.s[st:p.i]
		switch name {
		case "pi":
			return math.Pi, nil
		case "e":
			return math.E, nil
		}
		f, ok := funcs[name]
		if !ok {
			return 0, errors.New("func")
		}
		v, err := p.atom()
		if err != nil {
			return 0, err
		}
		return f(v), nil
	}
	st := p.i
	for p.i < len(p.s) && (p.s[p.i] >= '0' && p.s[p.i] <= '9' || p.s[p.i] == '.') {
		p.i++
	}
	if st == p.i {
		return 0, errors.New("num")
	}
	return strconv.ParseFloat(p.s[st:p.i], 64)
}

func fmtNumber(v float64) string {
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	s := strconv.FormatFloat(v, 'f', 10, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if uiEnglish() {
		return s
	}
	return strings.Replace(s, ".", ",", 1)
}

// fold lowers a string and strips Lithuanian (and common) accents so
// "nustatymai" finds "Nustatymai" and "zaidimai" finds "Žaidimai".
func fold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'ą', 'à', 'á', 'â', 'ä', 'ã':
			r = 'a'
		case 'č', 'ç', 'ć':
			r = 'c'
		case 'ę', 'ė', 'è', 'é', 'ê', 'ë':
			r = 'e'
		case 'į', 'ì', 'í', 'î', 'ï':
			r = 'i'
		case 'š', 'ś':
			r = 's'
		case 'ų', 'ū', 'ù', 'ú', 'û', 'ü':
			r = 'u'
		case 'ž', 'ź', 'ż':
			r = 'z'
		case 'ö', 'ó', 'ò', 'ô', 'õ':
			r = 'o'
		case 'ł':
			r = 'l'
		case 'ñ', 'ń':
			r = 'n'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// matchScore ranks how well query q matches name (both folded). 0 = no match.
func matchScore(name, q string) int {
	if q == "" {
		return 0
	}
	n := fold(name)
	q = fold(q)
	if n == q {
		return 1000
	}
	if strings.HasPrefix(n, q) {
		return 800 - len(n)
	}
	words := strings.FieldsFunc(n, func(r rune) bool { return r == ' ' || r == '-' || r == '_' || r == '.' || r == '(' })
	for _, w := range words {
		if strings.HasPrefix(w, q) {
			return 600 - len(n)
		}
	}
	// initials: "vsc" → "Visual Studio Code"
	if len(words) > 1 {
		var ini strings.Builder
		for _, w := range words {
			ini.WriteString(w[:1])
		}
		if strings.HasPrefix(ini.String(), q) {
			return 500 - len(n)
		}
	}
	if strings.Contains(n, q) {
		return 400 - len(n)
	}
	// subsequence
	j := 0
	for i := 0; i < len(n) && j < len(q); i++ {
		if n[i] == q[j] {
			j++
		}
	}
	if j == len(q) && len(q) >= 3 {
		return 150 - len(n)
	}
	return 0
}
