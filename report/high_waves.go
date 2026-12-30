package report

import (
	"encoding/json"

	"github.com/illiavikarenkoeducation-code/wave-data-analyzer/analyzer"
)

type wave struct {
	Number int     `json:"number"`
	Height float64 `json:"height"`
}

type waveReport struct {
	Area  string `json:"sea_area"`
	Total int    `json:"total_measurements"`
	Waves []wave `json:"waves_over_5m"`
}

// HighWaves зберігає номери вимірювань із початкового набору.
func HighWaves(d analyzer.Dataset) ([]byte, error) {
	r := waveReport{Area: d.Subject, Total: len(d.Values), Waves: []wave{}}
	for i, h := range d.Values {
		if h > 5 {
			r.Waves = append(r.Waves, wave{Number: i + 1, Height: h})
		}
	}
	return json.MarshalIndent(r, "", "  ")
}
