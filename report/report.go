package report

import (
	"bytes"
	"embed"
	"html/template"
	"time"
	"wave-data-analyzer/analyzer"
	"wave-data-analyzer/dataset"
)

//go:embed report.html
var files embed.FS

type View struct {
	File    dataset.File
	Result  analyzer.Result
	Mode    string
	Created time.Time
}

func Render(v View) ([]byte, error) {
	t, err := template.New("report.html").Option("missingkey=error").ParseFS(files, "report.html")
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	err = t.Execute(&b, v)
	return b.Bytes(), err
}
