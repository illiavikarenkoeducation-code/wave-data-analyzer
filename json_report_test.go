package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestOfflineJSONReport(t *testing.T) {
	for _, tc := range []struct{ name, values, waves string }{
		{"mixed", "[5,5.1,0,12,3]", `[{"number":2,"height":5.1},{"number":4,"height":12}]`},
		{"empty", "[5,0,4,5,3]", "[]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			input, output := filepath.Join(dir, "data.json"), filepath.Join(dir, "my report.json")
			data := `{"schema":1,"variant":5,"sea_area":"Black Sea","unit":"m","heights":` + tc.values + `,"source":"waves","obtained_at":"2026-12-26T14:06:58Z"}`
			if err := os.WriteFile(input, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			args := []string{"analyze", "--mode", "offline", "--input", input, "--json-report", output}
			if code := run(args, io.Discard, os.Stderr); code != 0 {
				t.Fatal(code)
			}
			b, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			var got, want any
			if err = json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			if err = json.Unmarshal([]byte(`{"sea_area":"Black Sea","total_measurements":5,"waves_over_5m":`+tc.waves+`}`), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %s, want %v", b, want)
			}
			if run(args, io.Discard, io.Discard) == 0 {
				t.Error("overwrote report")
			}
			args[len(args)-1] = input
			if run(args, io.Discard, io.Discard) == 0 {
				t.Error("overwrote input")
			}
		})
	}
}
