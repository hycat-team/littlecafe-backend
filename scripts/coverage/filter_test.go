package main

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

const testRules = `
exclude||/cmd/||
exclude||/contracts/openapi/||
exclude||/shared/infrastructure/media/||
exclude||_gen.go||
data|data-access|/infrastructure/persistence/||
data|data-access|/shared/infrastructure/messaging/||
layer|domain|/domain/|90|80
layer|application|/application/|78|80
sub|usecase|/application/usecase/|78|80
layer|shared-pkg|/shared/pkg/|85|80
layer|presentation|/presentation/|70|70
layer|delivery-contract|/contracts/grpcx/|70|70
layer|adapter|/infrastructure/|65|65
`

func mustRules(t *testing.T) []rule {
	t.Helper()
	rules, err := parseRules(strings.NewReader(testRules))
	if err != nil {
		t.Fatalf("parseRules: %v", err)
	}
	return rules
}

func TestParseBlockLine(t *testing.T) {
	b, err := parseBlockLine("github.com/hycat-team/littlecafe-backend/shared/pkg/id/id.go:12.2,14.18 2 1")
	if err != nil {
		t.Fatalf("parseBlockLine: %v", err)
	}
	if b.file != "github.com/hycat-team/littlecafe-backend/shared/pkg/id/id.go" {
		t.Fatalf("file = %q", b.file)
	}
	if b.startLine != 12 || b.endLine != 14 || b.stmts != 2 || b.count != 1 {
		t.Fatalf("block = %+v", b)
	}

	windows, err := parseBlockLine("C:/work/project/pkg/file.go:3.1,4.2 1 0")
	if err != nil {
		t.Fatalf("windows path: %v", err)
	}
	if windows.file != "C:/work/project/pkg/file.go" || windows.startLine != 3 || windows.endLine != 4 {
		t.Fatalf("windows block = %+v", windows)
	}

	for _, line := range []string{
		"",
		"garbage",
		"file.go:bad 1 1",
		"file.go:1.2,3.4 nope 1",
		"file.go:1.2,3.4 1 nope",
		"file.go:5.1,4.2 1 1",
	} {
		if _, err := parseBlockLine(line); err == nil {
			t.Fatalf("parseBlockLine(%q) unexpectedly succeeded", line)
		}
	}
}

func TestParseProfile(t *testing.T) {
	profile := "mode: atomic\n" +
		"github.com/hycat-team/littlecafe-backend/services/commerce/a.go:1.1,2.2 3 1\n" +
		"github.com/hycat-team/littlecafe-backend/services/commerce/a.go:2.2,3.3 1 0\n"
	blocks, mode, err := parseProfile(strings.NewReader(profile))
	if err != nil {
		t.Fatalf("parseProfile: %v", err)
	}
	if mode != "atomic" || len(blocks) != 2 {
		t.Fatalf("mode=%q blocks=%d", mode, len(blocks))
	}
	if blocks[0].stmts != 3 || blocks[0].count != 1 || blocks[1].count != 0 {
		t.Fatalf("blocks = %+v", blocks)
	}

	if _, _, err := parseProfile(strings.NewReader(profile[len("mode: atomic\n"):])); err == nil {
		t.Fatal("profile without mode unexpectedly succeeded")
	}
	if _, _, err := parseProfile(strings.NewReader("mode: atomic\n")); err == nil {
		t.Fatal("empty profile unexpectedly succeeded")
	}
	if _, _, err := parseProfile(strings.NewReader("mode: atomic\nbad line\n")); err == nil {
		t.Fatal("malformed profile unexpectedly succeeded")
	}
}

func TestParseRules(t *testing.T) {
	rules := mustRules(t)
	if len(rules) != 13 {
		t.Fatalf("rules len = %d", len(rules))
	}
	if rules[0].kind != ruleExclude || rules[0].pattern != "/cmd/" {
		t.Fatalf("first rule = %+v", rules[0])
	}
	var application rule
	for _, r := range rules {
		if r.name == "application" {
			application = r
		}
	}
	if application.kind != ruleLayer || application.min != 78 || application.diffMin != 80 {
		t.Fatalf("application rule = %+v", application)
	}

	for name, input := range map[string]string{
		"unknown kind":    "wat||/x/||",
		"missing pattern": "layer|domain||90|80",
		"missing name":    "layer||/x/|90|80",
		"bad min":         "layer|domain|/x/|101|80",
		"bad diff min":    "layer|domain|/x/|90|101",
		"no layer":        "exclude||/x/||",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseRules(strings.NewReader(input)); err == nil {
				t.Fatal("parseRules unexpectedly succeeded")
			}
		})
	}
}

func TestRepositoryRules(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	rules, err := loadRules(filepath.Join(filepath.Dir(file), "layers.txt"))
	if err != nil {
		t.Fatalf("loadRules: %v", err)
	}
	seen := make(map[string]rule)
	for _, r := range rules {
		seen[r.name] = r
	}
	if seen["domain"].min != 90 || seen["application"].min != 78 || seen["usecase"].min != 77.5 {
		t.Fatalf("unexpected business rules: %+v", seen)
	}
	dataCount := 0
	for _, r := range rules {
		if r.kind == ruleData {
			dataCount++
		}
	}
	if dataCount != 6 {
		t.Fatalf("data rules = %d, want 6", dataCount)
	}
}

func TestClassifyPaths(t *testing.T) {
	rules := mustRules(t)
	tests := []struct {
		path     string
		excluded bool
		data     bool
		primary  string
		subs     []string
	}{
		{
			path:    "services/commerce/internal/modules/identity/domain/entities/account.go",
			primary: "domain",
		},
		{
			path:    "services/commerce/internal/modules/identity/application/usecase/login_uc.go",
			primary: "application",
			subs:    []string{"usecase"},
		},
		{
			path:    "shared/pkg/utils/validation/validation.go",
			primary: "shared-pkg",
		},
		{
			path:    "services/commerce/internal/modules/identity/presentation/handler/auth.go",
			primary: "presentation",
		},
		{
			path: "services/commerce/internal/modules/identity/infrastructure/persistence/account.go",
			data: true,
		},
		{
			path: "shared/infrastructure/messaging/outbox_repo_impl.go",
			data: true,
		},
		{
			path:     "shared/infrastructure/media/cloudinary_service.go",
			excluded: true,
		},
		{
			path:     "services/commerce/cmd/commerce/main.go",
			excluded: true,
		},
		{
			path:     "contracts/openapi/api.gen.go",
			excluded: true,
		},
		{
			path:    "contracts/grpcx/dial.go",
			primary: "delivery-contract",
		},
		{
			path:    "services/commerce/internal/modules/identity/infrastructure/oauth/google.go",
			primary: "adapter",
		},
		{
			path: "shared/config/loader.go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := excludedByRules(tt.path, rules); got != tt.excluded {
				t.Fatalf("excluded = %v, want %v", got, tt.excluded)
			}
			if got := dataByRules(tt.path, rules); got != tt.data {
				t.Fatalf("data = %v, want %v", got, tt.data)
			}
			primary, ok := primaryRule(tt.path, rules)
			gotPrimary := ""
			if ok {
				gotPrimary = primary.name
			}
			if gotPrimary != tt.primary {
				t.Fatalf("primary = %q, want %q", gotPrimary, tt.primary)
			}
			var gotSubs []string
			for _, r := range subRules(tt.path, rules) {
				gotSubs = append(gotSubs, r.name)
			}
			if !reflect.DeepEqual(gotSubs, tt.subs) {
				t.Fatalf("subs = %v, want %v", gotSubs, tt.subs)
			}
		})
	}
}

func TestBuildReport(t *testing.T) {
	rules := mustRules(t)
	blocks := []block{
		{file: "services/commerce/internal/modules/identity/domain/entities/account.go", stmts: 10, count: 10, raw: "domain"},
		{file: "services/commerce/internal/modules/identity/application/mapper/mapper.go", stmts: 20, count: 0, raw: "application"},
		{file: "services/commerce/internal/modules/identity/application/usecase/login_uc.go", stmts: 30, count: 1, raw: "usecase"},
		{file: "shared/pkg/utils/validation/validation.go", stmts: 10, count: 0, raw: "shared-pkg"},
		{file: "services/commerce/internal/modules/identity/presentation/handler/auth.go", stmts: 10, count: 10, raw: "presentation"},
		{file: "services/commerce/internal/modules/identity/infrastructure/oauth/google.go", stmts: 10, count: 0, raw: "adapter"},
		{file: "services/commerce/internal/modules/identity/infrastructure/persistence/account.go", stmts: 20, count: 0, raw: "persistence"},
		{file: "shared/infrastructure/messaging/outbox_repo_impl.go", stmts: 30, count: 0, raw: "messaging"},
		{file: "shared/infrastructure/media/cloudinary_service.go", stmts: 5, count: 0, raw: "media"},
		{file: "services/commerce/cmd/commerce/main.go", stmts: 5, count: 0, raw: "cmd"},
		{file: "shared/config/loader.go", stmts: 5, count: 0, raw: "other"},
		{file: "contracts/grpcx/dial.go", stmts: 10, count: 10, raw: "grpcx"},
	}
	report := buildReport(blocks, rules, nil, defaultModulePrefix)

	if report.business.stmts != 105 || report.business.covered != 60 {
		t.Fatalf("business = %+v", report.business)
	}
	if report.data.stmts != 50 || report.data.covered != 0 {
		t.Fatalf("data = %+v", report.data)
	}
	if report.excludedStmts != 10 {
		t.Fatalf("excluded = %d", report.excludedStmts)
	}
	if len(report.businessRaw) != 8 {
		t.Fatalf("businessRaw = %d", len(report.businessRaw))
	}
	if len(report.dataRaw) != 2 {
		t.Fatalf("dataRaw = %d", len(report.dataRaw))
	}

	stats := make(map[string]*layerStat)
	for _, s := range report.layers {
		stats[s.name] = s
	}
	want := map[string]struct {
		stmts   int64
		covered int64
	}{
		"domain":            {10, 10},
		"application":       {50, 30},
		"usecase":           {30, 30},
		"shared-pkg":        {10, 0},
		"presentation":      {10, 10},
		"delivery-contract": {10, 10},
		"adapter":           {10, 0},
		"other":             {5, 0},
	}
	for name, expected := range want {
		s := stats[name]
		if s == nil {
			t.Fatalf("missing layer %q", name)
		}
		if s.stmts != expected.stmts || s.covered != expected.covered {
			t.Fatalf("%s = %+v, want %+v", name, s, expected)
		}
	}
}

func TestBuildLineCoverage(t *testing.T) {
	blocks := []block{
		{file: defaultModulePrefix + "services/commerce/x.go", startLine: 1, endLine: 2, stmts: 1, count: 0},
		{file: defaultModulePrefix + "services/commerce/x.go", startLine: 2, endLine: 3, stmts: 1, count: 1},
	}
	coverage := buildLineCoverage(blocks, defaultModulePrefix)
	lines := coverage["services/commerce/x.go"]
	if lines == nil {
		t.Fatal("missing file coverage")
	}
	if lines[1] {
		t.Fatal("line 1 should be uncovered")
	}
	if !lines[2] || !lines[3] {
		t.Fatalf("lines = %+v", lines)
	}
}

func TestParseGitDiff(t *testing.T) {
	diff := `diff --git a/services/commerce/foo.go b/services/commerce/foo.go
--- a/services/commerce/foo.go
+++ services/commerce/foo.go
@@ -1,2 +1,3 @@
-old
+new
@@ -10,0 +20,2 @@
+one
+two
diff --git a/new.go b/new.go
--- /dev/null
+++ new.go
@@ -0,0 +1,4 @@
+new file
diff --git a/deleted.go b/deleted.go
--- a/deleted.go
+++ /dev/null
@@ -1,2 +0,0 @@
-gone
`
	files, err := parseGitDiff(strings.NewReader(diff))
	if err != nil {
		t.Fatalf("parseGitDiff: %v", err)
	}
	if got := files["services/commerce/foo.go"]; !reflect.DeepEqual(got, []lineRange{{1, 3}, {20, 21}}) {
		t.Fatalf("foo ranges = %+v", got)
	}
	if got := files["new.go"]; !reflect.DeepEqual(got, []lineRange{{1, 4}}) {
		t.Fatalf("new ranges = %+v", got)
	}
	if _, ok := files["deleted.go"]; ok {
		t.Fatal("deleted file should be ignored")
	}

	quoted, err := parseGitDiff(strings.NewReader("+++ \"path with space.go\"\n@@ -0,0 +1,1 @@\n+x\n"))
	if err != nil {
		t.Fatalf("quoted path: %v", err)
	}
	if got := quoted["path with space.go"]; !reflect.DeepEqual(got, []lineRange{{1, 1}}) {
		t.Fatalf("quoted ranges = %+v", got)
	}
}

func TestComputeDiffStats(t *testing.T) {
	rules := mustRules(t)
	files := map[string][]lineRange{
		"services/commerce/internal/modules/identity/application/usecase/foo.go":         {{10, 11}, {20, 20}},
		"services/commerce/internal/modules/identity/infrastructure/persistence/repo.go": {{1, 2}},
		"services/commerce/cmd/commerce/main.go":                                         {{1, 1}},
		"services/commerce/internal/modules/identity/domain/entities/entity.go":          {{5, 5}},
	}
	lineCov := map[string]map[int]bool{
		"services/commerce/internal/modules/identity/application/usecase/foo.go":         {10: true, 11: false, 20: true},
		"services/commerce/internal/modules/identity/infrastructure/persistence/repo.go": {1: true},
		"services/commerce/cmd/commerce/main.go":                                         {1: true},
		"services/commerce/internal/modules/identity/domain/entities/entity.go":          {5: true},
	}
	stats, dataFiles := computeDiffStats(files, lineCov, rules, nil)

	application := stats["application"]
	if application == nil || application.total != 3 || application.covered != 2 {
		t.Fatalf("application diff = %+v", application)
	}
	usecase := stats["usecase"]
	if usecase == nil || usecase.total != 3 || usecase.covered != 2 {
		t.Fatalf("usecase diff = %+v", usecase)
	}
	domain := stats["domain"]
	if domain == nil || domain.total != 1 || domain.covered != 1 {
		t.Fatalf("domain diff = %+v", domain)
	}
	if len(dataFiles) != 1 || dataFiles[0] != "services/commerce/internal/modules/identity/infrastructure/persistence/repo.go" {
		t.Fatalf("dataFiles = %v", dataFiles)
	}
	if stats["adapter"] != nil || stats["presentation"] != nil {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestEvaluateReport(t *testing.T) {
	report := &coverageReport{
		business: layerStat{name: "business-total", stmts: 100, covered: 80},
		layers: []*layerStat{
			{name: "domain", stmts: 100, covered: 90, min: 90},
			{name: "application", stmts: 100, covered: 70, min: 80},
			{name: "usecase", stmts: 100, covered: 70, min: 80},
			{name: "empty", stmts: 0, min: 90},
			{name: "other"},
		},
	}
	failures := evaluateReport(report, 80)
	if len(failures) != 2 {
		t.Fatalf("failures = %+v", failures)
	}
	if failures[0].label != "application" || failures[1].label != "usecase" {
		t.Fatalf("failure labels = %+v", failures)
	}

	report.business.covered = 70
	failures = evaluateReport(report, 80)
	if len(failures) != 3 || failures[0].label != "business-total" {
		t.Fatalf("failures = %+v", failures)
	}
}

func TestWriteSummary(t *testing.T) {
	rules := mustRules(t)
	report := &coverageReport{
		business:      layerStat{name: "business-total", stmts: 100, covered: 80},
		data:          layerStat{name: "data-access", stmts: 20, covered: 2, data: true},
		excludedStmts: 10,
		layers: []*layerStat{
			{name: "domain", stmts: 10, covered: 10, min: 90},
			{name: "application", stmts: 50, covered: 40, min: 78},
			{name: "usecase", stmts: 30, covered: 24, min: 78, sub: true},
		},
	}
	diffStats := map[string]*diffStat{
		"application": {name: "application", covered: 4, total: 5},
		"usecase":     {name: "usecase", covered: 3, total: 4},
	}
	failures := []failure{{label: "application", actual: 70, min: 78}}

	path := filepath.Join(t.TempDir(), "summary.md")
	if err := writeSummary(path, report, diffStats, rules, []string{"services/x/repo.go"}, "origin/develop", 80, 0, failures); err != nil {
		t.Fatalf("writeSummary: %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	text := string(content)
	for _, want := range []string{
		"## Coverage",
		"| application | 50 | 40 | 80.0% | >=78.0% | PASS |",
		"Data access is report-only",
		"### Diff coverage",
		"Data-access files changed: 1",
		"### Failures",
		"`application`: 70.0% < 78.0%",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("summary missing %q:\n%s", want, text)
		}
	}
}

func TestWriteProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "coverage.out")
	if err := writeProfile(path, "atomic", []string{"a.go:1.1,2.2 1 1"}); err != nil {
		t.Fatalf("writeProfile: %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(content) != "mode: atomic\na.go:1.1,2.2 1 1\n" {
		t.Fatalf("content = %q", content)
	}
	if err := writeProfile("", "atomic", nil); err != nil {
		t.Fatalf("empty path: %v", err)
	}
}
