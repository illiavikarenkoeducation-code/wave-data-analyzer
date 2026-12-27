package main

import (
	"bufio"
	"fmt"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/waves"
	"math"
	"os"
	"strconv"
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
func main() {
	fmt.Println("Варіант 5. Морські хвилі. Висота, м; діапазон 0–12")
	fmt.Println("Категорії: до 0.5; до 2; до 5; понад 5 м")
	s := bufio.NewScanner(os.Stdin)
	fmt.Print("Кількість (5–100): ")
	if !s.Scan() {
		fmt.Println("Немає введення")
		return
	}
	n, err := strconv.Atoi(strings.TrimSpace(s.Text()))
	if err != nil || n < 5 || n > 100 {
		fmt.Println("Некоректна кількість")
		return
	}
	fmt.Print("Морська акваторія: ")
	if !s.Scan() {
		fmt.Println("Немає акваторії")
		return
	}
	subject := strings.TrimSpace(s.Text())
	if subject == "" {
		fmt.Println("Порожня акваторія")
		return
	}
	values, err := waves.Generate(n, subject)
	if err != nil {
		fmt.Println("Помилка генератора:", err)
		return
	}
	if len(values) != n {
		fmt.Println("Неправильна кількість значень")
		return
	}
	d, err := NewDataset(subject, values)
	if err != nil {
		fmt.Println(err)
		return
	}
	r, err := Analyze(d)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Акваторія:", subject, "\nВисоти (м):", values)
	printResult(r)
	fmt.Println("Повтори повним перебором:", SlowRepeats(values))
}
func printResult(r Result) {
	fmt.Printf("Кількість: %d\nСума: %.2f м\nМінімум: %.2f м\nМаксимум: %.2f м\nСереднє: %.2f м\n", r.Count, r.Sum, r.Min, r.Max, r.Mean)
	for _, c := range r.Categories {
		fmt.Printf("%s: %d\n", c.Name, c.Count)
	}
	fmt.Println("Повтори:", r.Repeats)
}
