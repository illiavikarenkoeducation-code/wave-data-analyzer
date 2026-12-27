package dataset

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/illiavikarenkoeducation-code/wave-data-analyzer/analyzer"
	"io"
	"os"
	"time"
)

const Limit = 1 << 20

type File struct {
	Schema   int       `json:"schema"`
	Variant  int       `json:"variant"`
	Subject  string    `json:"sea_area"`
	Unit     string    `json:"unit"`
	Values   []float64 `json:"heights"`
	Source   string    `json:"source"`
	Obtained time.Time `json:"obtained_at"`
	Seed     *int64    `json:"seed,omitempty"`
}

func (f File) Validate() error {
	if f.Schema != 1 || f.Variant != 5 || f.Unit != "m" || f.Source != "waves" || f.Obtained.IsZero() {
		return fmt.Errorf("некоректні метадані набору")
	}
	_, err := analyzer.NewDataset(f.Subject, f.Values)
	return err
}
func Encode(f File) ([]byte, error) {
	if err := f.Validate(); err != nil {
		return nil, err
	}
	return json.MarshalIndent(f, "", "  ")
}
func Read(path string) (File, error) {
	var f File
	h, err := os.Open(path)
	if err != nil {
		return f, err
	}
	defer h.Close()
	b, err := io.ReadAll(io.LimitReader(h, Limit+1))
	if err != nil {
		return f, err
	}
	if len(b) > Limit {
		return f, fmt.Errorf("файл перевищує 1 MiB")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&f); err != nil {
		return f, err
	}
	var extra any
	if err = dec.Decode(&extra); err != io.EOF {
		return f, fmt.Errorf("зайві дані після JSON")
	}
	return f, f.Validate()
}

// WriteNew creates a new file exclusively and removes only its own incomplete output.
func WriteNew(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		if e := os.Remove(path); e != nil {
			return fmt.Errorf("%v; очищення: %w", err, e)
		}
	}
	return err
}
