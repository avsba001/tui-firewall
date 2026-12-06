package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tui-tools/tui-kit/ui"
)

func TestChineseViewRuleCount(t *testing.T) {
	a, _ := newIptablesApp(t, 100, 24)
	a.lang = chinese
	total := len(a.visible)
	if total < 2 {
		t.Fatal("demo must have several rules")
	}
	expected := fmt.Sprintf("当前视图：%d 条规则  ·  ? 帮助", total)
	if a.defaultStatus() != expected {
		t.Fatal(a.defaultStatus())
	}
	a.height = 7
	if a.defaultStatus() != expected {
		t.Fatal("screen height changed the count")
	}
	a.filter = "test"
	a.visible = a.visible[:1]
	if got := a.defaultStatus(); got != fmt.Sprintf("筛选匹配 1 / %d 条规则  ·  ? 帮助", total) {
		t.Fatal(got)
	}
	a.lang = "en"
	if got := a.defaultStatus(); got != fmt.Sprintf("1 of %d rules  ·  ? for help", total) {
		t.Fatal(got)
	}
}

func TestChineseMissingDefaultPolicy(t *testing.T) {
	a, _ := newIptablesApp(t, 100, 24)
	a.group = "missing"
	a.lang = chinese
	send(t, a, "p")
	if a.mode != modeTable || !strings.Contains(a.View(), "当前视图没有可修改的默认策略。") {
		t.Fatal(a.View())
	}
	a.lang = "en"
	if !strings.Contains(a.View(), "this backend has no default policies") {
		t.Fatal(a.View())
	}
}

func TestChineseStatusDetails(t *testing.T) {
	a, _ := newIptablesApp(t, 42, 8)
	a.lang = chinese
	original := "iptables: chain FWGUARD_INPUT is a user chain: a rule here only runs if some other rule jumps to it, which this backend cannot promise; it writes to INPUT, FORWARD and OUTPUT"
	a.setStatus(ui.StatusError, original)
	if got := a.View(); !strings.Contains(got, "F2 详情") || !strings.Contains(got, "FWGUARD_INPUT") {
		t.Fatal(got)
	}
	a.Update(tea.KeyMsg{Type: tea.KeyF2})
	if a.mode != modeStatusDetails {
		t.Fatal("F2 did not open details")
	}
	var seen strings.Builder
	for i := 0; i < 12; i++ {
		got := a.View()
		if lipgloss.Width(got) > 42 {
			t.Fatal(got)
		}
		seen.WriteString(got)
		send(t, a, "down")
	}
	if !strings.Contains(seen.String(), "FWGUARD_INPUT") || !strings.Contains(seen.String(), "跳转") || !strings.Contains(seen.String(), "OUTPUT") || a.status != original {
		t.Fatal(seen.String())
	}
	send(t, a, "esc")
	a.openLogView()
	if got := a.statusDetails(); !strings.Contains(got, "实时防火墙日志仅支持 nftables") || !strings.Contains(got, "内核日志") {
		t.Fatal(got)
	}
	a.lang = "en"
	if got := a.statusDetails(); got != nftLiveLogOnly {
		t.Fatal(got)
	}
}
