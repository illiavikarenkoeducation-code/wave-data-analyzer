package analyzer

import (
	"math"
	"reflect"
	"testing"
)

func TestAnalyze(t *testing.T) {
	cases := []struct {
		name          string
		values        []float64
		sum, min, max float64
		cats          []Category
		repeats       []Repeat
		bad           bool
	}{
		{"mixed", []float64{0, 0.5, 2, 5, 6, 2}, 15.5, 0, 6, []Category{{"Спокійно", 2}, {"Невеликі хвилі", 2}, {"Значні хвилі", 1}, {"Небезпечні хвилі", 1}}, []Repeat{{2, 2}}, false},
		{"unique", []float64{0, 1, 2, 3, 12}, 18, 0, 12, []Category{{"Спокійно", 1}, {"Невеликі хвилі", 2}, {"Значні хвилі", 1}, {"Небезпечні хвилі", 1}}, nil, false},
		{"multiple", []float64{1, 2, 1, 2, 1}, 7, 1, 2, []Category{{"Спокійно", 0}, {"Невеликі хвилі", 5}, {"Значні хвилі", 0}, {"Небезпечні хвилі", 0}}, []Repeat{{1, 3}, {2, 2}}, false},
		{"short", []float64{1}, 0, 0, 0, nil, nil, true},
		{"invalid", []float64{1, 2, 3, 4, 13}, 0, 0, 0, nil, nil, true},
		{"nan", []float64{1, 2, 3, 4, math.NaN()}, 0, 0, 0, nil, nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, e := Analyze(Dataset{"Black Sea", c.values})
			if (e != nil) != c.bad {
				t.Fatalf("error %v", e)
			}
			if c.bad {
				return
			}
			if r.Sum != c.sum || r.Min != c.min || r.Max != c.max || r.Mean != c.sum/float64(len(c.values)) || !reflect.DeepEqual(r.Categories, c.cats) || !reflect.DeepEqual(r.Repeats, c.repeats) {
				t.Fatalf("unexpected %+v", r)
			}
			slow := SlowRepeats(c.values)
			if len(slow) != len(r.Repeats) {
				t.Fatal(slow, r.Repeats)
			}
			for i := range slow {
				if slow[i] != r.Repeats[i] {
					t.Fatal(slow, r.Repeats)
				}
			}
		})
	}
}
