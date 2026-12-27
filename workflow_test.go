package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflineDoesNotGenerate(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "data.json")
	content := `{"schema":1,"variant":5,"sea_area":"Black Sea","unit":"m","heights":[0,1,1,3,6],"source":"waves","obtained_at":"2026-01-01T00:00:00Z","seed":0}`
	if err := os.WriteFile(input, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	source := func(int, string, *int64) ([]float64, error) { calls++; return nil, nil }
	var out, errs bytes.Buffer
	code := runWithSource([]string{"analyze", "--mode", "offline", "--input", input}, &out, &errs, source)
	if code != 0 || calls != 0 || !strings.Contains(out.String(), "Середнє: 2.20") {
		t.Fatalf("code=%d calls=%d out=%s err=%s", code, calls, out.String(), errs.String())
	}
}
func TestPartialOutput(t *testing.T) {
	dir := t.TempDir()
	save := filepath.Join(dir, "data.json")
	html := filepath.Join(dir, "missing", "report.html")
	var out, errs bytes.Buffer
	code := run([]string{"analyze", "--count", "5", "--subject", "Black Sea", "--seed", "42", "--save", save, "--report", html}, &out, &errs)
	if code != 1 || !strings.Contains(out.String(), save) {
		t.Fatalf("code=%d out=%s err=%s", code, out.String(), errs.String())
	}
	if _, err := os.Stat(save); err != nil {
		t.Fatal(err)
	}
}
func TestInvalidFlagsNoFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "same")
	cases := [][]string{
		{"analyze", "--mode", "offline", "--seed", "0"},
		{"analyze", "--mode", "offline", "--count", "0"},
		{"analyze", "--mode", "other"},
		{"analyze", "--mode", "offline", "--input", ""},
		{"analyze", "--count", "5", "--subject", "Sea", "--save", path, "--report", path},
	}
	for _, args := range cases {
		var out, errs bytes.Buffer
		if code := run(args, &out, &errs); code != 2 {
			t.Errorf("%v: code %d", args, code)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("unexpected file: %v", err)
		}
	}
}
