package main

import (
	"bufio"
	"fmt"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/waves"
	"wave-data-analyzer/analyzer"

	"os"
	"strconv"
	"strings"
)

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
	d, err := analyzer.NewDataset(subject, values)
	if err != nil {
		fmt.Println(err)
		return
	}
	r, err := analyzer.Analyze(d)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Акваторія:", subject, "\nВисоти (м):", values)
	printResult(r)
	fmt.Println("Повтори повним перебором:", analyzer.SlowRepeats(values))
}
func printResult(r analyzer.Result) {
	fmt.Printf("Кількість: %d\nСума: %.2f м\nМінімум: %.2f м\nМаксимум: %.2f м\nСереднє: %.2f м\n", r.Count, r.Sum, r.Min, r.Max, r.Mean)
	for _, c := range r.Categories {
		fmt.Printf("%s: %d\n", c.Name, c.Count)
	}
	fmt.Println("Повтори:", r.Repeats)
}
