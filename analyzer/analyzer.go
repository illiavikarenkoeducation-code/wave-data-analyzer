package analyzer

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

type Height float64
type Dataset struct {
	Subject string
	Values  []float64
}
type Repeat struct {
	Value float64
	Count int
}
type Category struct {
	Name  string
	Count int
}
type Result struct {
	Count               int
	Sum, Min, Max, Mean float64
	Median              float64
	Categories          []Category
	Repeats             []Repeat
}

func NewDataset(subject string, values []float64) (Dataset, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" || utf8.RuneCountInString(subject) > 100 {
		return Dataset{}, fmt.Errorf("акваторія має містити 1–100 символів")
	}
	if len(values) < 5 || len(values) > 100 {
		return Dataset{}, fmt.Errorf("потрібно 5–100 значень")
	}
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 12 {
			return Dataset{}, fmt.Errorf("висота поза діапазоном 0–12: %v", v)
		}
	}
	return Dataset{subject, append([]float64(nil), values...)}, nil
}
func (h Height) Category() int {
	switch {
	case h <= 0.5:
		return 0
	case h <= 2:
		return 1
	case h <= 5:
		return 2
	default:
		return 3
	}
}
func Analyze(d Dataset) (Result, error) {
	valid, err := NewDataset(d.Subject, d.Values)
	if err != nil {
		return Result{}, err
	}
	v := valid.Values
	r := Result{Count: len(v), Min: v[0], Max: v[0]}
	names := []string{"Спокійно", "Невеликі хвилі", "Значні хвилі", "Небезпечні хвилі"}
	counts := make(map[int]int)
	freq := make(map[float64]int)
	for _, h := range v {
		r.Sum += h
		if h < r.Min {
			r.Min = h
		}
		if h > r.Max {
			r.Max = h
		}
		counts[Height(h).Category()]++
		freq[h]++
	}
	r.Mean = r.Sum / float64(len(v))
	for i, n := range names {
		r.Categories = append(r.Categories, Category{n, counts[i]})
	}
	seen := make(map[float64]bool)
	for _, h := range v {
		if !seen[h] && freq[h] > 1 {
			r.Repeats = append(r.Repeats, Repeat{h, freq[h]})
		}
		seen[h] = true
	}
	// NewDataset створив копію, тому порядок вимірювань у d не зміниться.
	slices.Sort(v)
	mid := len(v) / 2
	r.Median = v[mid]
	if len(v)%2 == 0 {
		r.Median = (v[mid-1] + v[mid]) / 2
	}
	return r, nil
}

// SlowRepeats is an independent quadratic check for the teaching example.
func SlowRepeats(v []float64) []Repeat {
	out := []Repeat{}
	for i, x := range v {
		earlier := false
		for j := 0; j < i; j++ {
			if v[j] == x {
				earlier = true
				break
			}
		}
		if earlier {
			continue
		}
		n := 0
		for _, y := range v {
			if y == x {
				n++
			}
		}
		if n > 1 {
			out = append(out, Repeat{x, n})
		}
	}
	return out
}
