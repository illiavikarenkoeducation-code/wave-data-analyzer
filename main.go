package main

import (
	"flag"
	"fmt"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/waves"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
	"wave-data-analyzer/analyzer"
)

const version = "1.0.0"

func help(w io.Writer) {
	fmt.Fprintln(w, "wave-data-analyzer — варіант 5, морські хвилі")
	fmt.Fprintln(w, "Команди: analyze, help, version")
	fmt.Fprintln(w, "analyze --count 5..100 --subject 'Black Sea' [--seed 42]")
}
func run(args []string, out, errout io.Writer) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		help(errout)
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		if len(args) != 1 {
			fmt.Fprintln(errout, "Зайві аргументи")
			return 2
		}
		help(out)
		return 0
	case "version", "--version":
		if len(args) != 1 {
			fmt.Fprintln(errout, "Зайві аргументи")
			return 2
		}
		fmt.Fprintln(out, version)
		return 0
	case "analyze":
	default:
		fmt.Fprintln(errout, "Невідома команда:", args[0])
		return 2
	}
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(errout)
	count := fs.Int("count", 0, "кількість 5–100")
	subject := fs.String("subject", "", "морська акваторія")
	seed := fs.Int64("seed", 0, "контрольне значення")
	if err := fs.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	present := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { present[f.Name] = true })
	*subject = strings.TrimSpace(*subject)
	if fs.NArg() != 0 || !present["count"] || !present["subject"] || *count < 5 || *count > 100 || *subject == "" || utf8.RuneCountInString(*subject) > 100 {
		fmt.Fprintln(errout, "Потрібні count 5–100 і непорожній subject до 100 символів, без зайвих аргументів")
		return 2
	}
	var values []float64
	var err error
	if present["seed"] {
		values, err = waves.GenerateWithSeed(*count, *subject, *seed)
	} else {
		values, err = waves.Generate(*count, *subject)
	}
	if err != nil {
		fmt.Fprintln(errout, "Генератор:", err)
		return 1
	}
	if len(values) != *count {
		fmt.Fprintln(errout, "Неправильна кількість значень")
		return 1
	}
	d, err := analyzer.NewDataset(*subject, values)
	if err != nil {
		fmt.Fprintln(errout, err)
		return 1
	}
	r, err := analyzer.Analyze(d)
	if err != nil {
		fmt.Fprintln(errout, err)
		return 1
	}
	printAnalysis(out, d, r)
	return 0
}
func printAnalysis(w io.Writer, d analyzer.Dataset, r analyzer.Result) {
	fmt.Fprintf(w, "Акваторія: %s\nВисоти (м): %v\nКількість: %d\nСума: %.2f\nМінімум: %.2f\nМаксимум: %.2f\nСереднє: %.2f\n", d.Subject, d.Values, r.Count, r.Sum, r.Min, r.Max, r.Mean)
	fmt.Fprintf(w, "Медіана: %.2f\n", r.Median)
	for _, c := range r.Categories {
		fmt.Fprintf(w, "%s: %d\n", c.Name, c.Count)
	}
	if len(r.Repeats) == 0 {
		fmt.Fprintln(w, "Повторів немає")
	}
	for _, v := range r.Repeats {
		fmt.Fprintln(w, "Повтор", strconv.FormatFloat(v.Value, 'g', -1, 64), "кількість", v.Count)
	}
}
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
