package main

import (
	"bytes"
	"testing"
)

func TestCLI(t *testing.T) {
	cases := []struct {
		args []string
		code int
	}{
		{[]string{"help"}, 0}, {[]string{"version"}, 0},
		{[]string{"analyze", "--count", "5", "--subject", "Black Sea", "--seed", "42"}, 0},
		{[]string{"analyze", "--count", "100", "--subject", "Black Sea", "--seed", "0"}, 0},
		{[]string{"analyze", "--count", "4", "--subject", "Sea"}, 2},
		{[]string{"analyze", "--count", "101", "--subject", "Sea"}, 2},
		{[]string{"analyze", "--count", "0", "--subject", "Sea"}, 2},
		{[]string{"analyze", "--count", "-1", "--subject", "Sea"}, 2},
		{[]string{"analyze", "--count", "abc", "--subject", "Sea"}, 2},
		{[]string{"analyze", "--count", "5", "--subject", "  "}, 2},
		{[]string{"analyze", "--mode", "offline", "--seed", "0"}, 2},
		{[]string{"analyze", "--mode", "offline", "--input", "missing.json"}, 1},
		{[]string{"analyze", "--count", "5", "--subject=-Sea", "--seed", "42"}, 0},
		{[]string{"nope"}, 2},
	}
	for _, c := range cases {
		t.Run(c.args[0], func(t *testing.T) {
			var out, err bytes.Buffer
			code := run(c.args, &out, &err)
			if code != c.code {
				t.Fatalf("got %d want %d: %s", code, c.code, err.String())
			}
		})
	}
}
