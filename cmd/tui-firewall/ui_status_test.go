package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tui-tools/tui-kit/ui"
)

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
