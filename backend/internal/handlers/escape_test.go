package handlers

import "testing"

func TestEscapeLike(t *testing.T) {
	cases := map[string]string{
		"witcher": "witcher",
		"100%":    `100\%`,
		"a_b":     `a\_b`,
		`c:\x`:    `c:\\x`,
	}
	for in, want := range cases {
		if got := escapeLike(in); got != want {
			t.Errorf("escapeLike(%q) = %q, want %q", in, got, want)
		}
	}
}
