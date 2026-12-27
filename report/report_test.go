package report

import (
	"bytes"
	"github.com/illiavikarenkoeducation-code/wave-data-analyzer/analyzer"
	"github.com/illiavikarenkoeducation-code/wave-data-analyzer/dataset"
	"html/template"
	"strings"
	"testing"
	"time"
)

func TestEscaping(t *testing.T) {
	f := dataset.File{Subject: "<script>document.title='test'</script>", Values: []float64{0, 1, 2, 3, 6}}
	d, e := analyzer.NewDataset(f.Subject, f.Values)
	if e != nil {
		t.Fatal(e)
	}
	r, e := analyzer.Analyze(d)
	if e != nil {
		t.Fatal(e)
	}
	b, e := Render(View{File: f, Result: r, Mode: "offline", Created: time.Now()})
	if e != nil {
		t.Fatal(e)
	}
	s := string(b)
	if strings.Contains(s, "<script>") || !strings.Contains(s, "&lt;script&gt;") {
		t.Fatal("unsafe output")
	}
}

func TestBadTemplate(t *testing.T) {
	for _, text := range []string{"{{", "{{.MissingField}}"} {
		tmpl, err := template.New("bad").Option("missingkey=error").Parse(text)
		if err == nil {
			var out bytes.Buffer
			err = tmpl.Execute(&out, View{})
		}
		if err == nil {
			t.Errorf("expected template error for %q", text)
		}
	}
}
