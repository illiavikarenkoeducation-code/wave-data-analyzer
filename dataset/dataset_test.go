package dataset

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fixture() File {
	return File{Schema: 1, Variant: 5, Subject: "Black Sea", Unit: "m", Values: []float64{0.2, 1.1, 1.1, 3, 6}, Source: "waves", Obtained: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
}
func TestRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "data.json")
	b, e := Encode(fixture())
	if e != nil {
		t.Fatal(e)
	}
	if e = WriteNew(p, b); e != nil {
		t.Fatal(e)
	}
	f, e := Read(p)
	if e != nil || len(f.Values) != 5 || f.Values[2] != 1.1 {
		t.Fatal(f, e)
	}
	if e = WriteNew(p, []byte("bad")); e == nil {
		t.Fatal("overwrite accepted")
	}
	after, _ := os.ReadFile(p)
	if !bytes.Equal(after, b) {
		t.Fatal("file changed")
	}
}
func TestReject(t *testing.T) {
	good, _ := Encode(fixture())
	cases := map[string][]byte{"empty": {}, "broken": []byte("{"), "unknown": bytes.Replace(good, []byte("\"schema\""), []byte("\"extra\""), 1), "second": append(append([]byte{}, good...), []byte("{}")...), "large": bytes.Repeat([]byte(" "), Limit+1), "schema": bytes.Replace(good, []byte("\"schema\": 1"), []byte("\"schema\": 2"), 1)}
	for name, b := range cases {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "bad.json")
			if e := os.WriteFile(p, b, 0600); e != nil {
				t.Fatal(e)
			}
			if _, e := Read(p); e == nil {
				t.Fatal("expected rejection")
			}
		})
	}
}

func TestInvalidMetadata(t *testing.T) {
	cases := map[string]string{
		"variant": `{"schema":1,"variant":4,"sea_area":"Sea","unit":"m","heights":[0,1,2,3,4],"source":"waves","obtained_at":"2026-01-01T00:00:00Z"}`,
		"time":    `{"schema":1,"variant":5,"sea_area":"Sea","unit":"m","heights":[0,1,2,3,4],"source":"waves","obtained_at":"bad"}`,
		"range":   `{"schema":1,"variant":5,"sea_area":"Sea","unit":"m","heights":[0,1,2,3,13],"source":"waves","obtained_at":"2026-01-01T00:00:00Z"}`,
		"missing": `{"schema":1,"variant":5}`,
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "data.json")
			if err := os.WriteFile(p, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := Read(p); err == nil {
				t.Fatal("expected rejection")
			}
		})
	}
}
