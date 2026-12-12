package main

import "testing"

func TestCalc(t *testing.T) {
	cfg.Language = "lt"
	cases := map[string]float64{"2+2": 4, "12*7": 84, "(1+2)*3": 9, "2^10": 1024, "10/4": 2.5, "1,5+1": 2.5, "sqrt 16": 4, "50%": 0.5, "7 % 3": 1, "-3+5": 2}
	for in, want := range cases {
		got, ok := calc(in)
		if !ok || got != want {
			t.Errorf("calc(%q) = %v %v, want %v", in, got, ok, want)
		}
	}
	for _, bad := range []string{"42", "hello", "xbox", "", "2+", "1/0"} {
		if _, ok := calc(bad); ok {
			t.Errorf("calc(%q) should fail", bad)
		}
	}
}

func TestMatch(t *testing.T) {
	cfg.Language = "lt"
	if matchScore("Nustatymai", "nust") == 0 || matchScore("Žaidimai", "zaid") == 0 {
		t.Error("prefix/accent match")
	}
	if matchScore("Visual Studio Code", "vsc") == 0 || matchScore("Visual Studio Code", "code") == 0 {
		t.Error("initials/word match")
	}
	if matchScore("Notepad", "zzz") != 0 {
		t.Error("no match expected")
	}
	if matchScore("Notepad", "note") <= matchScore("OneNote", "note") {
		t.Error("prefix should rank higher")
	}
	if fmtNumber(2.5) != "2,5" || fmtNumber(84) != "84" {
		t.Error(fmtNumber(2.5))
	}
}
