package analyzer

import (
	"slices"
	"testing"
)

func TestMedianPreservesOrder(t *testing.T) {
	for _, tc := range []struct {
		values []float64
		want   float64
	}{
		{[]float64{8, 2, 1, 4, 9}, 4},
		{[]float64{10, 2, 1, 9, 4, 7}, 5.5},
		{[]float64{7, 1, 7, 1, 7}, 7},
	} {
		d := Dataset{Subject: "Black Sea", Values: slices.Clone(tc.values)}
		r, err := Analyze(d)
		if err != nil {
			t.Fatal(err)
		}
		if r.Median != tc.want || !slices.Equal(d.Values, tc.values) {
			t.Errorf("input %v: median %v, want %v; order %v", tc.values, r.Median, tc.want, d.Values)
		}
	}
}
