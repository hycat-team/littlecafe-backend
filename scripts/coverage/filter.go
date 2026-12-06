// Command filter trims a Go coverage profile to the project's business-code
// scope, reports statement coverage by layer, and optionally enforces coverage
// on lines changed by a pull request.
//
// It is run directly with `go run scripts/coverage/filter.go` so it stays
// outside every workspace module.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	defaultExcludes     = "cmd/,internal/di/,internal/bootstrap/,database/migrations/,contracts/openapi/,shared/provider.go,_gen.go,.pb.go,_mock.go,mocks/,tests/"
	defaultRules        = "scripts/coverage/layers.txt"
	defaultModulePrefix = "github.com/hycat-team/littlecafe-backend/"
)

type block struct {
	file      string
	startLine int
	endLine   int
	stmts     int64
	count     int64
	raw       string
}

type ruleKind int

const (
	ruleExclude ruleKind = iota
	ruleData
	ruleLayer
	ruleSub
)

type rule struct {
	kind    ruleKind
	name    string
	pattern string
	min     float64
	diffMin float64
}

type layerStat struct {
	name    string
	stmts   int64
	covered int64
	min     float64
	diffMin float64
	data    bool
	sub     bool
}

type coverageReport struct {
	business      layerStat
	data          layerStat
	layers        []*layerStat
	excludedStmts int64
	businessRaw   []string
	dataRaw       []string
}

type failure struct {
	label  string
	actual float64
	min    float64
}

type lineRange struct {
	start int
	end   int
}

type diffStat struct {
	name      string
	covered   int
	total     int
	uncovered []string
}

func main() {
	in := flag.String("in", "coverage/coverage.out", "input coverage profile")
	out := flag.String("out", "coverage/coverage.business.out", "output business coverage profile")
	outData := flag.String("out-data", "coverage/coverage.data-access.out", "output data-access coverage profile")
	rulesPath := flag.String("rules", defaultRules, "layer rules file")
	exclude := flag.String("exclude", defaultExcludes, "comma-separated path fragments to exclude")
	min := flag.Float64("min", 0, "minimum business statement coverage percentage; 0 disables the check")
	diffBase := flag.String("diff-base", "", "git base ref for diff coverage; empty disables the check")
	diffMin := flag.Float64("diff-min", 0, "override minimum diff coverage percentage; 0 uses per-layer rules")
	summary := flag.String("summary", "", "optional Markdown summary output path")
	modulePrefix := flag.String("module-prefix", defaultModulePrefix, "module import path prefix used in the coverage profile")
	maxUncovered := flag.Int("max-uncovered", 100, "maximum number of uncovered changed lines to print; 0 prints all")
	flag.Parse()

	excludes := splitList(*exclude)
	rules, err := loadRules(*rulesPath)
	if err != nil {
		fatal("%v", err)
	}
	blocks, mode, err := loadProfile(*in)
	if err != nil {
		fatal("%v", err)
	}

	report := buildReport(blocks, rules, excludes, *modulePrefix)
	if report.business.stmts == 0 {
		fatal("profile %s has no statements inside the business coverage scope", *in)
	}
	if err := writeProfile(*out, mode, report.businessRaw); err != nil {
		fatal("write business profile: %v", err)
	}
	if err := writeProfile(*outData, mode, report.dataRaw); err != nil {
		fatal("write data-access profile: %v", err)
	}

	printTable(report, *min)
	failures := evaluateReport(report, *min)

	var (
		diffStats map[string]*diffStat
		dataFiles []string
	)
	if strings.TrimSpace(*diffBase) != "" {
		files, err := runGitDiff(*diffBase)
		if err != nil {
			fatal("%v", err)
		}
		lineCov := buildLineCoverage(blocks, *modulePrefix)
		diffStats, dataFiles = computeDiffStats(files, lineCov, rules, excludes)
		failures = append(failures, printDiff(*diffBase, diffStats, rules, dataFiles, *diffMin, *maxUncovered)...)
	}

	if err := writeSummary(*summary, report, diffStats, rules, dataFiles, *diffBase, *min, *diffMin, failures); err != nil {
		fatal("write summary: %v", err)
	}
	if len(failures) > 0 {
		printFailures(failures)
		os.Exit(1)
	}
}

func loadProfile(path string) ([]block, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, "", fmt.Errorf("open profile: %w", err)
	}
	defer f.Close()
	return parseProfile(f)
}

func parseProfile(r io.Reader) ([]block, string, error) {
	var (
		mode   string
		blocks []block
	)
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "mode:") {
			mode = strings.TrimSpace(strings.TrimPrefix(line, "mode:"))
			continue
		}
		b, err := parseBlockLine(line)
		if err != nil {
			return nil, mode, err
		}
		blocks = append(blocks, b)
	}
	if err := scanner.Err(); err != nil {
		return nil, mode, fmt.Errorf("read profile: %w", err)
	}
	if mode == "" {
		return nil, "", errors.New("profile has no mode header")
	}
	if len(blocks) == 0 {
		return nil, mode, errors.New("profile has no coverage blocks")
	}
	return blocks, mode, nil
}

func parseBlockLine(line string) (block, error) {
	fields := strings.Fields(line)
	if len(fields) < 3 {
		return block{}, fmt.Errorf("invalid coverage line %q: expected at least 3 fields", line)
	}
	loc := fields[0]
	colon := strings.LastIndex(loc, ":")
	if colon < 1 {
		return block{}, fmt.Errorf("invalid coverage line %q: missing file separator", line)
	}
	span := loc[colon+1:]
	comma := strings.Index(span, ",")
	if comma < 1 {
		return block{}, fmt.Errorf("invalid coverage line %q: missing range separator", line)
	}
	start, err := parseLineNumber(span[:comma])
	if err != nil {
		return block{}, fmt.Errorf("invalid coverage line %q: %w", line, err)
	}
	end, err := parseLineNumber(span[comma+1:])
	if err != nil {
		return block{}, fmt.Errorf("invalid coverage line %q: %w", line, err)
	}
	stmts, err := strconv.ParseInt(fields[len(fields)-2], 10, 64)
	if err != nil {
		return block{}, fmt.Errorf("invalid coverage line %q: statement count: %w", line, err)
	}
	count, err := strconv.ParseInt(fields[len(fields)-1], 10, 64)
	if err != nil {
		return block{}, fmt.Errorf("invalid coverage line %q: hit count: %w", line, err)
	}
	if start > end {
		return block{}, fmt.Errorf("invalid coverage line %q: start line exceeds end line", line)
	}
	return block{
		file:      loc[:colon],
		startLine: start,
		endLine:   end,
		stmts:     stmts,
		count:     count,
		raw:       line,
	}, nil
}

func parseLineNumber(s string) (int, error) {
	dot := strings.Index(s, ".")
	if dot < 1 {
		return 0, fmt.Errorf("invalid line.column %q", s)
	}
	line, err := strconv.Atoi(s[:dot])
	if err != nil {
		return 0, err
	}
	if line < 1 {
		return 0, fmt.Errorf("line number must be positive")
	}
	return line, nil
}

func loadRules(path string) ([]rule, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open rules: %w", err)
	}
	defer f.Close()
	rules, err := parseRules(f)
	if err != nil {
		return nil, fmt.Errorf("parse rules %s: %w", path, err)
	}
	return rules, nil
}

func parseRules(r io.Reader) ([]rule, error) {
	var rules []rule
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 16*1024), 256*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) < 3 || len(parts) > 5 {
			return nil, fmt.Errorf("line %d: expected kind|name|path-fragment|min|diff-min", lineNo)
		}
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		var kind ruleKind
		switch parts[0] {
		case "exclude":
			kind = ruleExclude
		case "data":
			kind = ruleData
		case "layer":
			kind = ruleLayer
		case "sub":
			kind = ruleSub
		default:
			return nil, fmt.Errorf("line %d: unknown rule kind %q", lineNo, parts[0])
		}
		pattern := parts[2]
		if pattern == "" {
			return nil, fmt.Errorf("line %d: path fragment is required", lineNo)
		}
		name := parts[1]
		if kind == ruleData && name == "" {
			name = "data-access"
		}
		if (kind == ruleLayer || kind == ruleSub) && name == "" {
			return nil, fmt.Errorf("line %d: layer name is required", lineNo)
		}
		var min, diffMin float64
		var err error
		if len(parts) > 3 && parts[3] != "" {
			min, err = parsePercentage(parts[3])
			if err != nil {
				return nil, fmt.Errorf("line %d: min: %w", lineNo, err)
			}
		}
		if len(parts) > 4 && parts[4] != "" {
			diffMin, err = parsePercentage(parts[4])
			if err != nil {
				return nil, fmt.Errorf("line %d: diff-min: %w", lineNo, err)
			}
		}
		rules = append(rules, rule{
			kind:    kind,
			name:    name,
			pattern: pattern,
			min:     min,
			diffMin: diffMin,
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	hasLayer := false
	for _, r := range rules {
		if r.kind == ruleLayer || r.kind == ruleSub {
			hasLayer = true
			break
		}
	}
	if !hasLayer {
		return nil, errors.New("rules contain no layer entries")
	}
	return rules, nil
}

func parsePercentage(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if v < 0 || v > 100 {
		return 0, fmt.Errorf("percentage %q is outside 0..100", s)
	}
	return v, nil
}

func splitList(s string) []string {
	var out []string
	for _, item := range strings.Split(s, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func repoPath(file, modulePrefix string) string {
	file = filepath.ToSlash(file)
	if modulePrefix != "" {
		prefix := modulePrefix
		if !strings.HasSuffix(prefix, "/") {
			prefix += "/"
		}
		if i := strings.Index(file, prefix); i >= 0 {
			return file[i+len(prefix):]
		}
	}
	if i := strings.Index(file, "littlecafe-backend/"); i >= 0 {
		return file[i+len("littlecafe-backend/"):]
	}
	return strings.TrimPrefix(file, "./")
}

func pathMatches(path, fragment string) bool {
	if strings.Contains(path, fragment) {
		return true
	}
	if strings.HasPrefix(fragment, "/") {
		return strings.Contains("/"+path, fragment)
	}
	return false
}

func matchesAny(path string, fragments []string) bool {
	for _, fragment := range fragments {
		if pathMatches(path, fragment) {
			return true
		}
	}
	return false
}

func excludedByRules(path string, rules []rule) bool {
	for _, r := range rules {
		if r.kind == ruleExclude && pathMatches(path, r.pattern) {
			return true
		}
	}
	return false
}

func dataByRules(path string, rules []rule) bool {
	for _, r := range rules {
		if r.kind == ruleData && pathMatches(path, r.pattern) {
			return true
		}
	}
	return false
}

func primaryRule(path string, rules []rule) (rule, bool) {
	if excludedByRules(path, rules) || dataByRules(path, rules) {
		return rule{}, false
	}
	for _, r := range rules {
		if r.kind == ruleLayer && pathMatches(path, r.pattern) {
			return r, true
		}
	}
	return rule{}, false
}

func subRules(path string, rules []rule) []rule {
	var out []rule
	for _, r := range rules {
		if r.kind == ruleSub && pathMatches(path, r.pattern) {
			out = append(out, r)
		}
	}
	return out
}

func uniqueLayerRules(rules []rule) []rule {
	var out []rule
	index := make(map[string]int)
	for _, r := range rules {
		if r.kind != ruleLayer && r.kind != ruleSub {
			continue
		}
		if i, ok := index[r.name]; ok {
			if r.min > out[i].min {
				out[i].min = r.min
			}
			if r.diffMin > out[i].diffMin {
				out[i].diffMin = r.diffMin
			}
			continue
		}
		index[r.name] = len(out)
		out = append(out, r)
	}
	return out
}

func buildReport(blocks []block, rules []rule, excludes []string, modulePrefix string) *coverageReport {
	report := &coverageReport{
		business: layerStat{name: "business-total"},
		data:     layerStat{name: "data-access", data: true},
	}
	byName := make(map[string]*layerStat)
	for _, r := range uniqueLayerRules(rules) {
		s := &layerStat{
			name:    r.name,
			min:     r.min,
			diffMin: r.diffMin,
			sub:     r.kind == ruleSub,
		}
		byName[r.name] = s
		report.layers = append(report.layers, s)
	}

	var other *layerStat
	for _, b := range blocks {
		if matchesAny(b.file, excludes) || excludedByRules(b.file, rules) {
			report.excludedStmts += b.stmts
			continue
		}
		path := repoPath(b.file, modulePrefix)
		if dataByRules(path, rules) {
			addBlock(&report.data, b)
			report.dataRaw = append(report.dataRaw, b.raw)
			continue
		}

		addBlock(&report.business, b)
		report.businessRaw = append(report.businessRaw, b.raw)

		if primary, ok := primaryRule(path, rules); ok {
			if s := byName[primary.name]; s != nil {
				addBlock(s, b)
			}
		} else {
			if other == nil {
				other = &layerStat{name: "other"}
				report.layers = append(report.layers, other)
			}
			addBlock(other, b)
		}
		for _, sub := range subRules(path, rules) {
			if s := byName[sub.name]; s != nil {
				addBlock(s, b)
			}
		}
	}
	return report
}

func addBlock(s *layerStat, b block) {
	s.stmts += b.stmts
	if b.count > 0 {
		s.covered += b.stmts
	}
}

func percent(covered, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(covered) / float64(total) * 100
}

func linePercent(covered, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(covered) / float64(total) * 100
}

func gateLabel(s *layerStat) string {
	if s.data {
		return "report-only"
	}
	if s.min <= 0 {
		return "-"
	}
	return fmt.Sprintf(">=%.1f%%", s.min)
}

func statusLabel(s *layerStat) string {
	if s.data {
		return "INFO"
	}
	if s.stmts == 0 || s.min <= 0 {
		return "-"
	}
	if percent(s.covered, s.stmts)+1e-9 >= s.min {
		return "PASS"
	}
	return "FAIL"
}

func printTable(report *coverageReport, globalMin float64) {
	fmt.Printf("%-20s %8s %8s %8s  %-12s %s\n", "layer", "stmts", "covered", "cover", "gate", "status")
	for _, s := range report.layers {
		printLayerRow(s)
	}
	printLayerRow(&report.data)
	report.business.min = globalMin
	printLayerRow(&report.business)
	fmt.Printf("excluded (wiring/generated): %d statements\n", report.excludedStmts)
	if report.data.stmts > 0 {
		fmt.Println("note: data-access is report-only until DB-backed integration tests run in CI.")
	}
}

func printLayerRow(s *layerStat) {
	if s.stmts == 0 {
		fmt.Printf("%-20s %8d %8s %8s  %-12s %s\n", s.name, 0, "-", "n/a", gateLabel(s), "-")
		return
	}
	fmt.Printf("%-20s %8d %8d %7.1f%%  %-12s %s\n", s.name, s.stmts, s.covered, percent(s.covered, s.stmts), gateLabel(s), statusLabel(s))
}

func evaluateReport(report *coverageReport, globalMin float64) []failure {
	var failures []failure
	if globalMin > 0 && report.business.stmts > 0 {
		if p := percent(report.business.covered, report.business.stmts); p+1e-9 < globalMin {
			failures = append(failures, failure{label: "business-total", actual: p, min: globalMin})
		}
	}
	for _, s := range report.layers {
		if s.min <= 0 || s.stmts == 0 {
			continue
		}
		if p := percent(s.covered, s.stmts); p+1e-9 < s.min {
			failures = append(failures, failure{label: s.name, actual: p, min: s.min})
		}
	}
	return failures
}

func printFailures(failures []failure) {
	fmt.Fprintln(os.Stderr, "coverage gate failed:")
	for _, f := range failures {
		fmt.Fprintf(os.Stderr, "  %s: %.1f%% < %.1f%%\n", f.label, f.actual, f.min)
	}
}

func writeProfile(path, mode string, raw []string) error {
	if path == "" {
		return nil
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	var b strings.Builder
	b.WriteString("mode: ")
	b.WriteString(mode)
	b.WriteByte('\n')
	for _, line := range raw {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func buildLineCoverage(blocks []block, modulePrefix string) map[string]map[int]bool {
	coverage := make(map[string]map[int]bool)
	for _, b := range blocks {
		path := repoPath(b.file, modulePrefix)
		lines := coverage[path]
		if lines == nil {
			lines = make(map[int]bool)
			coverage[path] = lines
		}
		covered := b.count > 0
		for line := b.startLine; line <= b.endLine; line++ {
			if covered {
				lines[line] = true
			} else if _, ok := lines[line]; !ok {
				lines[line] = false
			}
		}
	}
	return coverage
}

func runGitDiff(base string) (map[string][]lineRange, error) {
	base = strings.TrimSpace(base)
	if base == "" {
		return nil, nil
	}
	args := []string{
		"-c", "core.quotePath=false",
		"diff", "--unified=0", "--no-color", "--no-ext-diff",
		"--no-prefix", "--diff-filter=ACMR",
		base + "...HEAD", "--", "*.go",
	}
	cmd := exec.Command("git", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git diff %s...HEAD failed: %w: %s", base, err, strings.TrimSpace(string(out)))
	}
	return parseGitDiff(bytes.NewReader(out))
}

func parseGitDiff(r io.Reader) (map[string][]lineRange, error) {
	files := make(map[string][]lineRange)
	var current string
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "+++ "):
			path := strings.TrimSpace(strings.TrimPrefix(line, "+++ "))
			if path == "/dev/null" {
				current = ""
			} else {
				current = unquotePath(path)
			}
		case strings.HasPrefix(line, "@@ "):
			if current == "" {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) < 3 || !strings.HasPrefix(fields[2], "+") {
				return nil, fmt.Errorf("invalid diff hunk %q", line)
			}
			start, count, err := parseHunkRange(strings.TrimPrefix(fields[2], "+"))
			if err != nil {
				return nil, fmt.Errorf("invalid diff hunk %q: %w", line, err)
			}
			if count > 0 {
				files[current] = append(files[current], lineRange{start: start, end: start + count - 1})
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return files, nil
}

func parseHunkRange(spec string) (int, int, error) {
	parts := strings.SplitN(spec, ",", 2)
	start, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}
	count := 1
	if len(parts) == 2 {
		count, err = strconv.Atoi(parts[1])
		if err != nil {
			return 0, 0, err
		}
	}
	if start < 0 || count < 0 {
		return 0, 0, fmt.Errorf("negative hunk range")
	}
	return start, count, nil
}

func unquotePath(path string) string {
	path = strings.TrimSpace(path)
	if strings.HasPrefix(path, "\"") {
		if unquoted, err := strconv.Unquote(path); err == nil {
			return unquoted
		}
	}
	return path
}

func computeDiffStats(files map[string][]lineRange, lineCov map[string]map[int]bool, rules []rule, excludes []string) (map[string]*diffStat, []string) {
	stats := make(map[string]*diffStat)
	dataSet := make(map[string]bool)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, file := range names {
		path := filepath.ToSlash(file)
		if matchesAny(path, excludes) || excludedByRules(path, rules) {
			continue
		}
		if dataByRules(path, rules) {
			dataSet[path] = true
			continue
		}
		primary, ok := primaryRule(path, rules)
		if !ok {
			continue
		}
		cov := lineCov[path]
		if cov == nil {
			continue
		}
		subs := subRules(path, rules)
		for _, rg := range files[file] {
			for line := rg.start; line <= rg.end; line++ {
				covered, ok := cov[line]
				if !ok {
					continue
				}
				addDiffLine(stats, primary.name, path, line, covered)
				for _, sub := range subs {
					addDiffLine(stats, sub.name, path, line, covered)
				}
			}
		}
	}

	dataFiles := make([]string, 0, len(dataSet))
	for file := range dataSet {
		dataFiles = append(dataFiles, file)
	}
	sort.Strings(dataFiles)
	return stats, dataFiles
}

func addDiffLine(stats map[string]*diffStat, name, path string, line int, covered bool) {
	s := stats[name]
	if s == nil {
		s = &diffStat{name: name}
		stats[name] = s
	}
	s.total++
	if covered {
		s.covered++
		return
	}
	s.uncovered = append(s.uncovered, fmt.Sprintf("%s:%d", path, line))
}

func printDiff(base string, stats map[string]*diffStat, rules []rule, dataFiles []string, override float64, maxUncovered int) []failure {
	fmt.Printf("\ndiff coverage: %s...HEAD\n", base)
	var (
		failures  []failure
		printed   bool
		uncovered []string
	)
	for _, r := range uniqueLayerRules(rules) {
		s := stats[r.name]
		if s == nil || s.total == 0 {
			continue
		}
		min := r.diffMin
		if override > 0 {
			min = override
		}
		p := linePercent(s.covered, s.total)
		status := "-"
		if min > 0 {
			if p+1e-9 >= min {
				status = "PASS"
			} else {
				status = "FAIL"
				failures = append(failures, failure{label: "diff:" + r.name, actual: p, min: min})
			}
		}
		fmt.Printf("  %-20s %3d/%-3d lines %6.1f%%  %-12s %s\n", r.name, s.covered, s.total, p, diffGateLabel(min), status)
		printed = true
		uncovered = append(uncovered, s.uncovered...)
	}
	if !printed {
		fmt.Println("  no coverable changed lines in gated layers")
	}
	if len(dataFiles) > 0 {
		fmt.Printf("  data-access: %d file(s) changed; report-only until DB-backed integration tests run in CI\n", len(dataFiles))
		for i, file := range dataFiles {
			if i == 10 {
				fmt.Printf("    ... and %d more\n", len(dataFiles)-i)
				break
			}
			fmt.Printf("    %s\n", file)
		}
	}
	if len(uncovered) > 0 {
		uncovered = uniqueSorted(uncovered)
		if maxUncovered <= 0 || len(uncovered) <= maxUncovered {
			fmt.Println("  uncovered changed lines:")
			for _, line := range uncovered {
				fmt.Printf("    %s\n", line)
			}
		} else {
			fmt.Println("  uncovered changed lines:")
			for _, line := range uncovered[:maxUncovered] {
				fmt.Printf("    %s\n", line)
			}
			fmt.Printf("    ... and %d more\n", len(uncovered)-maxUncovered)
		}
	}
	return failures
}

func diffGateLabel(min float64) string {
	if min <= 0 {
		return "-"
	}
	return fmt.Sprintf(">=%.0f%%", min)
}

func uniqueSorted(items []string) []string {
	sort.Strings(items)
	out := items[:0]
	for _, item := range items {
		if len(out) == 0 || out[len(out)-1] != item {
			out = append(out, item)
		}
	}
	return out
}

func writeSummary(path string, report *coverageReport, diffStats map[string]*diffStat, rules []rule, dataFiles []string, diffBase string, globalMin, diffOverride float64, failures []failure) error {
	if path == "" {
		return nil
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	var b strings.Builder
	b.WriteString("## Coverage\n\n")
	b.WriteString("| Layer | Statements | Covered | Coverage | Gate | Status |\n")
	b.WriteString("|---|---:|---:|---:|---|---|\n")
	for _, s := range report.layers {
		writeSummaryLayer(&b, s)
	}
	writeSummaryLayer(&b, &report.data)
	report.business.min = globalMin
	writeSummaryLayer(&b, &report.business)
	fmt.Fprintf(&b, "| excluded | %d | - | - | - | - |\n", report.excludedStmts)
	b.WriteString("\n")

	if report.data.stmts > 0 {
		b.WriteString("Data access is report-only until DB-backed integration tests run in CI.\n\n")
	}

	if strings.TrimSpace(diffBase) != "" {
		b.WriteString("### Diff coverage\n\n")
		fmt.Fprintf(&b, "Base: `%s...HEAD`\n\n", diffBase)
		b.WriteString("| Layer | Lines | Covered | Coverage | Gate | Status |\n")
		b.WriteString("|---|---:|---:|---:|---|---|\n")
		printed := false
		for _, r := range uniqueLayerRules(rules) {
			s := diffStats[r.name]
			if s == nil || s.total == 0 {
				continue
			}
			min := r.diffMin
			if diffOverride > 0 {
				min = diffOverride
			}
			p := linePercent(s.covered, s.total)
			status := "-"
			if min > 0 {
				if p+1e-9 >= min {
					status = "PASS"
				} else {
					status = "FAIL"
				}
			}
			fmt.Fprintf(&b, "| %s | %d | %d | %.1f%% | %s | %s |\n", r.name, s.total, s.covered, p, diffGateLabel(min), status)
			printed = true
		}
		if !printed {
			b.WriteString("| _no coverable changed lines_ | 0 | 0 | - | - | - |\n")
		}
		b.WriteString("\n")
		if len(dataFiles) > 0 {
			fmt.Fprintf(&b, "Data-access files changed: %d (not gated until DB integration lands).\n\n", len(dataFiles))
		}
	}

	if len(failures) > 0 {
		b.WriteString("### Failures\n\n")
		for _, f := range failures {
			fmt.Fprintf(&b, "- `%s`: %.1f%% < %.1f%%\n", f.label, f.actual, f.min)
		}
		b.WriteString("\n")
	}

	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func writeSummaryLayer(b *strings.Builder, s *layerStat) {
	if s.stmts == 0 {
		fmt.Fprintf(b, "| %s | 0 | 0 | n/a | %s | - |\n", s.name, gateLabel(s))
		return
	}
	fmt.Fprintf(b, "| %s | %d | %d | %.1f%% | %s | %s |\n", s.name, s.stmts, s.covered, percent(s.covered, s.stmts), gateLabel(s), statusLabel(s))
}

func fatal(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
