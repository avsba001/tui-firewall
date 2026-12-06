package main

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/tui-tools/tui-kit/ui"
)

const nftLiveLogOnly = "the live firewall log is an nftables feature: it streams the kernel log the `log` statement writes"

var iptablesMessages = []struct {
	pattern     *regexp.Regexp
	translation string
}{
	{regexp.MustCompile(`^chain (.+?) is a user chain: a rule here only runs if some other rule jumps to it, which this backend cannot promise; it writes to INPUT, FORWARD and OUTPUT$`), "链 ${1} 是自定义链。只有其他规则跳转到它时，链内规则才会执行。本工具无法确认跳转关系，只能修改 INPUT、FORWARD 和 OUTPUT。"},
	{regexp.MustCompile(`^chain (.+?) belongs to (.+?), which rebuilds it every time it starts: a rule added here would be lost, so it is not written to$`), "链 ${1} 由 ${2} 管理。该服务每次启动都会重建此链，因此界面仅供查看。"},
	{regexp.MustCompile(`^table (.+?) is shown, not changed: this backend writes filter rules into INPUT, FORWARD and OUTPUT only$`), "表 ${1} 仅供查看。本工具只修改 filter 表中的 INPUT、FORWARD 和 OUTPUT。"},
}

// Translate application-owned diagnostics at presentation time. Keep the
// backend messages intact for --check and other machine-readable output.
func (l uiLanguage) statusText(message string) string {
	if l != chinese {
		return message
	}
	if translated := l.text(message); translated != message {
		return translated
	}
	prefix, text := "", message
	if body, ok := strings.CutPrefix(message, "iptables: "); ok {
		prefix, text = "iptables: ", body
	}
	for _, entry := range iptablesMessages {
		if entry.pattern.MatchString(text) {
			return prefix + entry.pattern.ReplaceAllString(text, entry.translation)
		}
	}
	return message
}

func (a *app) tableStatus() (ui.StatusKind, string) {
	if a.model.Warning != "" && a.statusKind != ui.StatusError {
		return ui.StatusWarn, a.model.Warning
	}
	return a.statusKind, a.status
}

func (a *app) statusDetails() string {
	_, message := a.tableStatus()
	if message == "" {
		return a.defaultStatus()
	}
	return a.lang.statusText(message)
}

func (a *app) statusDetailsView() string {
	title := a.theme.Title.Render(ui.Truncate("状态详情", a.width))
	footer := a.theme.Muted.Render(ui.Truncate("↑/↓ 滚动 · Esc 返回", a.width))
	lines := ui.WrapBody(a.statusDetails(), max(a.width-2, 1))
	room := max(a.height-4, 1)
	a.statusOffset = min(max(a.statusOffset, 0), max(len(lines)-room, 0))
	end := min(a.statusOffset+room, len(lines))
	return lipgloss.JoinVertical(lipgloss.Left, title, "", strings.Join(lines[a.statusOffset:end], "\n"), "", footer)
}

func (a *app) statusSummary() string {
	text := a.statusDetails()
	if lipgloss.Width(text) > a.width-2 || strings.Contains(text, "\n") {
		const hint = "F2 详情"
		first, _, _ := strings.Cut(text, "\n")
		if a.width <= lipgloss.Width(hint)+3 {
			return hint
		}
		return ui.Truncate(first, a.width-2-lipgloss.Width(hint)-2) + "  " + hint
	}
	return text
}
