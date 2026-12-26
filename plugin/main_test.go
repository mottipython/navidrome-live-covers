package main

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	if m := showDate.FindStringSubmatch("Phish · 2013-07-19 · Alpine"); m == nil || m[0] != "2013-07-19" {
		t.Errorf("date not found: %v", m)
	}
	if showDate.MatchString("Album 1899-01-01") {
		t.Error("matched out-of-range year")
	}
	if got := norm("Ph!sh – Live '13"); got != "phshlive13" {
		t.Errorf("norm = %q", got)
	}
}

func FuzzNorm(f *testing.F) {
	f.Add("Phish")
	f.Add("A.C/D-C ☃")
	f.Fuzz(func(t *testing.T, s string) {
		n := norm(s)
		if n != norm(n) || strings.ContainsAny(n, " -_./") {
			t.Errorf("norm(%q) = %q not clean/idempotent", s, n)
		}
	})
}

func FuzzShowDate(f *testing.F) {
	f.Add("Phish · 2013-07-19 · Alpine Valley")
	f.Add("1999-99-99")
	f.Fuzz(func(t *testing.T, s string) {
		if m := showDate.FindStringSubmatch(s); m != nil && (len(m) != 4 || m[0] != m[1]+"-"+m[2]+"-"+m[3]) {
			t.Errorf("bad match %q for %q", m, s)
		}
		_ = discTail.ReplaceAllString(s, "")
	})
}

func TestHasDate(t *testing.T) {
	for _, c := range []struct {
		title, date string
		want        bool
	}{
		{"Cornell 5/8/77", "5/8/77", true},
		{"Boston 11/5/77", "1/5/77", false},
		{"Cornell 5/8/1977", "5/8/19", false},
		{"11/5/77 and 1/5/77", "1/5/77", true},
	} {
		if got := hasDate(c.title, c.date); got != c.want {
			t.Errorf("hasDate(%q, %q) = %v", c.title, c.date, got)
		}
	}
}

func TestQuoted(t *testing.T) {
	if got := quoted(`"Weird Al" \ Yankovic`); got != `\"Weird Al\" \\ Yankovic` {
		t.Errorf("quoted = %s", got)
	}
}

func TestTooLittleToSearchFor(t *testing.T) {
	if img, err := datedRelease("", "1977", "05", "08"); img != "" || err != nil {
		t.Errorf("no artist: %q, %v", img, err)
	}
	if img, err := releaseGroup("Band", "???"); img != "" || err != nil {
		t.Errorf("no letters in the title: %q, %v", img, err)
	}
}
