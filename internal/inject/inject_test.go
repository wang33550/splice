package inject

import (
	"database/sql"
	"strings"
	"testing"
	"time"
)

func TestFormatDenyHitEnglishAndChinese(t *testing.T) {
	exit := 0
	en := FormatDenyHit("Bash", "npm test", &exit, 5*time.Minute, "12 passed")
	for _, want := range []string{"already ran", "Bash", "5 min ago", "exit 0", "npm test", "12 passed"} {
		if !strings.Contains(en, want) {
			t.Errorf("EN missing %q in output:\n%s", want, en)
		}
	}

	zh := FormatDenyHitWithLang(LangZH, "Bash", "npm test", &exit, 5*time.Minute, "12 passed")
	for _, want := range []string{"上次已运行", "Bash", "5 分钟前", "exit 0", "npm test", "12 passed"} {
		if !strings.Contains(zh, want) {
			t.Errorf("ZH missing %q in output:\n%s", want, zh)
		}
	}
}

func TestFormatAskReasonOmitsExitWhenNil(t *testing.T) {
	en := FormatAskReason("Read", "/tmp/x.go", nil, time.Second, "content")
	if strings.Contains(en, "exit") {
		t.Errorf("ask reason should not mention exit when ec is nil:\n%s", en)
	}
	if !strings.Contains(en, "/tmp/x.go") {
		t.Errorf("missing label; got %s", en)
	}
	if !strings.Contains(en, "splice: detected a duplicate tool call after context compaction") {
		t.Errorf("missing splice header; got %s", en)
	}

	zh := FormatAskReasonWithLang(LangZH, "Read", "/tmp/x.go", nil, time.Second, "content")
	if !strings.Contains(zh, "splice: 检测到压缩后重复执行") {
		t.Errorf("missing ZH splice header; got %s", zh)
	}
}

func TestFormatTerminalHitContextIncludesFollowupTrail(t *testing.T) {
	exit := 0
	after := []EventDescriptor{
		{ToolName: "Bash", Label: "git status --porcelain", Output: "clean", Status: "ok",
			ExitCode: sql.NullInt64{Int64: 0, Valid: true}},
		{ToolName: "Bash", Label: "tail -n 20 sim.log", Output: "progress=80%", Status: "ok",
			ExitCode: sql.NullInt64{Int64: 0, Valid: true}},
		{ToolName: "Read", Label: "/tmp/report.txt", Output: "final note", Status: "ok"},
	}

	en := FormatTerminalHitContext("Bash", "npm test", &exit, 3*time.Minute, "12 passed", after)
	for _, want := range []string{
		"Repeated call: npm test",
		"Previous output:",
		"12 passed",
		"git status --porcelain",
		"tail -n 20 sim.log",
		"progress=80%",
		"/tmp/report.txt",
		"pre-compaction historical",
		"re-queried if current state is needed",
	} {
		if !strings.Contains(en, want) {
			t.Errorf("EN terminal context missing %q in:\n%s", want, en)
		}
	}

	zh := FormatTerminalHitContextWithLang(LangZH, "Bash", "npm test", &exit, 3*time.Minute, "12 passed", after)
	for _, want := range []string{
		"重复调用：npm test",
		"重复调用的上次输出",
		"12 passed",
		"压缩前历史结果",
		"如需要当前状态应重新查询",
	} {
		if !strings.Contains(zh, want) {
			t.Errorf("ZH terminal context missing %q in:\n%s", want, zh)
		}
	}
}

func TestFormatTerminalHitContextEmptyFollowup(t *testing.T) {
	en := FormatTerminalHitContext("Read", "/tmp/a.go", nil, time.Second, "content", nil)
	for _, want := range []string{"No other tool calls were observed", "/tmp/a.go", "content"} {
		if !strings.Contains(en, want) {
			t.Errorf("EN empty terminal context missing %q in:\n%s", want, en)
		}
	}
	zh := FormatTerminalHitContextWithLang(LangZH, "Read", "/tmp/a.go", nil, time.Second, "content", nil)
	for _, want := range []string{"未观察到其他工具调用", "/tmp/a.go", "content"} {
		if !strings.Contains(zh, want) {
			t.Errorf("ZH empty terminal context missing %q in:\n%s", want, zh)
		}
	}
}

func TestFormatInFlightEmptyAfter(t *testing.T) {
	en := FormatInFlight("Bash", "npm run dev", time.Minute, nil)
	for _, want := range []string{"Previously started Bash", "No other tool calls were observed", "Guidance:", "ps"} {
		if !strings.Contains(en, want) {
			t.Errorf("EN empty-after branch missing %q in:\n%s", want, en)
		}
	}
	zh := FormatInFlightWithLang(LangZH, "Bash", "npm run dev", time.Minute, nil)
	for _, want := range []string{"上次启动 Bash", "未观察到其他工具调用", "建议", "ps"} {
		if !strings.Contains(zh, want) {
			t.Errorf("ZH empty-after branch missing %q in:\n%s", want, zh)
		}
	}
}

func TestFormatInFlightWithCausalChain(t *testing.T) {
	after := []EventDescriptor{
		{ToolName: "Bash", Label: "git status", Output: "clean", Status: "ok",
			ExitCode: sql.NullInt64{Int64: 0, Valid: true}},
		{ToolName: "Edit", Label: "/main.go", Output: "", Status: "ok"},
		{ToolName: "Bash", Label: "go test", Output: "ok    foo  1.234s", Status: "ok",
			ExitCode: sql.NullInt64{Int64: 0, Valid: true}},
	}
	en := FormatInFlight("Bash", "docker compose up", time.Minute, after)
	for _, want := range []string{"Previously started Bash", "following tool calls ran", "git status", "/main.go", "go test", "final result is still unknown"} {
		if !strings.Contains(en, want) {
			t.Errorf("EN causal-chain branch missing %q in:\n%s", want, en)
		}
	}
	zh := FormatInFlightWithLang(LangZH, "Bash", "docker compose up", time.Minute, after)
	for _, want := range []string{"上次启动 Bash", "依次发生了", "git status", "/main.go", "go test", "原任务本身的最终结果仍未知"} {
		if !strings.Contains(zh, want) {
			t.Errorf("ZH causal-chain branch missing %q in:\n%s", want, zh)
		}
	}
}

func TestFormatInFlightPreservesFullList(t *testing.T) {
	after := make([]EventDescriptor, 20)
	for i := range after {
		after[i] = EventDescriptor{ToolName: "Bash", Label: "ls", Status: "ok"}
	}
	got := FormatInFlight("Bash", "long task", time.Minute, after)
	if !strings.Contains(got, "20. Bash ls") {
		t.Errorf("expected full event list through item 20; got:\n%s", got)
	}
}

func TestHumanDurationBuckets(t *testing.T) {
	cases := []struct {
		d      time.Duration
		wantEN string
		wantZH string
	}{
		{500 * time.Millisecond, "just now", "刚刚"},
		{2 * time.Second, "2 s", "2 秒"},
		{2 * time.Minute, "2 min", "2 分钟"},
		{2 * time.Hour, "2.0 hr", "2.0 小时"},
	}
	for _, tc := range cases {
		if got := humanDurationWithLang(tc.d, LangEN); got != tc.wantEN {
			t.Errorf("humanDuration EN(%v) = %q, want %q", tc.d, got, tc.wantEN)
		}
		if got := humanDurationWithLang(tc.d, LangZH); got != tc.wantZH {
			t.Errorf("humanDuration ZH(%v) = %q, want %q", tc.d, got, tc.wantZH)
		}
	}
}

func TestNormalizeLang(t *testing.T) {
	if got := NormalizeLang("zh"); got != LangZH {
		t.Fatalf("zh -> %q", got)
	}
	if got := NormalizeLang("zh-CN"); got != LangZH {
		t.Fatalf("zh-CN -> %q", got)
	}
	if got := NormalizeLang("Chinese"); got != LangZH {
		t.Fatalf("Chinese -> %q", got)
	}
	if got := NormalizeLang(""); got != LangEN {
		t.Fatalf("empty -> %q", got)
	}
	if got := NormalizeLang("en-US"); got != LangEN {
		t.Fatalf("en-US -> %q", got)
	}
}

func TestTruncateLong(t *testing.T) {
	long := strings.Repeat("a", maxOutputChars+500)
	got := truncate(long, maxOutputChars)
	if !strings.HasSuffix(got, "... (truncated)") {
		t.Errorf("expected truncation marker; got %q (len=%d)", got[len(got)-30:], len(got))
	}
}
