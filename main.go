package main

import (
	"flag"
	"fmt"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/waves"
	"github.com/illiavikarenkoeducation-code/wave-data-analyzer/analyzer"
	"github.com/illiavikarenkoeducation-code/wave-data-analyzer/dataset"
	"github.com/illiavikarenkoeducation-code/wave-data-analyzer/report"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const version = "1.1.0"

func help(w io.Writer) {
	fmt.Fprintln(w, "wave-data-analyzer — варіант 5")
	fmt.Fprintln(w, "Команди: analyze, help, version")
	fmt.Fprintln(w, "analyze [--mode online|offline] [--count 5..100 --subject TEXT] [--seed N] [--save NEW.json] [--input dataset.json] [--report NEW.html] [--json-report NEW.json]")
	fmt.Fprintln(w, "Online за замовчуванням. Offline читає JSON і підтримує --json-report для хвиль понад 5 м. Наявні файли не перезаписуються.")
}

type sourceFunc func(int, string, *int64) ([]float64, error)

func generate(count int, subject string, seed *int64) ([]float64, error) {
	if seed != nil {
		return waves.GenerateWithSeed(count, subject, *seed)
	}
	return waves.Generate(count, subject)
}
func run(args []string, out, errout io.Writer) int {
	return runWithSource(args, out, errout, generate)
}
func runWithSource(args []string, out, errout io.Writer, source sourceFunc) int {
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
	mode := fs.String("mode", "online", "online або offline")
	count := fs.Int("count", 0, "кількість 5–100")
	subject := fs.String("subject", "", "морська акваторія")
	seed := fs.Int64("seed", 0, "контрольне значення")
	input := fs.String("input", "dataset.json", "вхідний JSON")
	save := fs.String("save", "", "новий JSON")
	html := fs.String("report", "", "новий HTML")
	jsonReport := fs.String("json-report", "", "шлях до нового JSON-звіту (offline)")
	if err := fs.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	seen := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { seen[f.Name] = true })
	bad := func(s string) int { fmt.Fprintln(errout, s); return 2 }
	fail := func(e error) int { fmt.Fprintln(errout, e); return 1 }
	if fs.NArg() != 0 || (*mode != "online" && *mode != "offline") {
		return bad("Невідомий режим або зайві аргументи")
	}
	for _, p := range []struct{ key, val string }{{"input", *input}, {"save", *save}, {"report", *html}, {"json-report", *jsonReport}} {
		if seen[p.key] && strings.TrimSpace(p.val) == "" {
			return bad("Порожній шлях: " + p.key)
		}
	}
	if *mode == "online" {
		if seen["json-report"] {
			return bad("--json-report доступний лише в режимі offline")
		}
		*subject = strings.TrimSpace(*subject)
		if seen["input"] || !seen["count"] || !seen["subject"] || *count < 5 || *count > 100 || *subject == "" || utf8.RuneCountInString(*subject) > 100 {
			return bad("Online потребує count 5–100 і subject до 100 символів; input заборонено")
		}
	} else if seen["count"] || seen["subject"] || seen["seed"] || seen["save"] {
		return bad("Offline забороняє count, subject, seed, save")
	}
	jsonPath := *save
	if seen["json-report"] {
		jsonPath = *jsonReport
	}
	if jsonPath != "" && seen["report"] {
		a, e := filepath.Abs(jsonPath)
		if e != nil {
			return fail(e)
		}
		b, e := filepath.Abs(*html)
		if e != nil {
			return fail(e)
		}
		if a == b {
			return bad("Шляхи JSON і HTML збігаються")
		}
	}
	var f dataset.File
	if *mode == "offline" {
		var err error
		f, err = dataset.Read(*input)
		if err != nil {
			return fail(fmt.Errorf("читання %s: %w", *input, err))
		}
	} else {
		var v []float64
		var err error
		var chosenSeed *int64
		if seen["seed"] {
			chosenSeed = seed
		}
		v, err = source(*count, *subject, chosenSeed)
		if err != nil {
			return fail(err)
		}
		if len(v) != *count {
			return fail(fmt.Errorf("неправильна кількість"))
		}
		f = dataset.File{Schema: 1, Variant: 5, Subject: *subject, Unit: "m", Values: v, Source: "waves", Obtained: time.Now().UTC()}
		if seen["seed"] {
			f.Seed = seed
		}
	}
	if err := f.Validate(); err != nil {
		return fail(err)
	}
	d, err := analyzer.NewDataset(f.Subject, f.Values)
	if err != nil {
		return fail(err)
	}
	r, err := analyzer.Analyze(d)
	if err != nil {
		return fail(err)
	}
	var jb, hb []byte
	if seen["save"] {
		jb, err = dataset.Encode(f)
		if err != nil {
			return fail(err)
		}
	}
	if seen["report"] {
		hb, err = report.Render(report.View{File: f, Result: r, Mode: *mode, Created: time.Now().UTC()})
		if err != nil {
			return fail(err)
		}
	}
	if seen["json-report"] {
		jb, err = report.HighWaves(d)
		if err != nil {
			return fail(err)
		}
	}
	if jsonPath != "" {
		if err = dataset.WriteNew(jsonPath, jb); err != nil {
			return fail(err)
		}
		fmt.Fprintln(out, "Збережено JSON:", jsonPath)
	}
	if seen["report"] {
		if err = dataset.WriteNew(*html, hb); err != nil {
			return fail(err)
		}
		fmt.Fprintln(out, "Збережено HTML:", *html)
	}
	printAnalysis(out, d, r)
	return 0
}
func printAnalysis(w io.Writer, d analyzer.Dataset, r analyzer.Result) {
	fmt.Fprintf(w, "Акваторія: %s\nВисоти (м): %v\nКількість: %d\nСума: %.2f\nМінімум: %.2f\nМаксимум: %.2f\nСереднє: %.2f\n", d.Subject, d.Values, r.Count, r.Sum, r.Min, r.Max, r.Mean)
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
