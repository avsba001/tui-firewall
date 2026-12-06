package main

import (
	"fmt"
	"strings"

	"github.com/tui-tools/tui-kit/ui"
)

// Keep the original Picker as the source of truth for navigation and selection.
func (a *app) pickerView() string {
	p := &a.picker
	if a.lang != chinese {
		return p.View(a.theme, a.width, a.height)
	}
	t := a.theme
	inner := min(max(a.width-8, 24), 76)
	content := max(inner-t.Dialog.GetHorizontalFrameSize(), 12)
	title := a.lang.text(p.Title)
	switch a.pickerFor {
	case pickerPolicyValue:
		title = fmt.Sprintf("选择%s策略", menuLabels.get(string(a.pendingSlot)))
	case pickerExtra:
		title = fmt.Sprintf("%s 操作", a.backend.Name())
	}
	var lines []string
	for _, line := range ui.Wrap(title, content) {
		lines = append(lines, t.Title.Render(line))
	}
	if p.Filter != "" {
		lines = append(lines, t.Muted.Render("筛选：")+t.Accent.Render(ui.Truncate(p.Filter, max(content-6, 1))))
	}
	lines = append(lines, "")
	footer := renderFormHints(t, []ui.KeyHint{{Key: "↑/↓", Desc: "移动"}, {Key: "输入", Desc: "筛选原值"}, {Key: "enter", Desc: "选择"}, {Key: "esc", Desc: "取消"}}, content)
	options := p.Visible()
	if len(options) == 0 {
		empty := "没有可选项"
		if p.Filter != "" {
			empty = "没有匹配项"
		}
		lines = append(lines, t.Muted.Render(empty))
	} else {
		room := max(a.height-t.Dialog.GetVerticalFrameSize()-len(lines)-strings.Count(footer, "\n")-3, 1)
		cursor := min(max(p.Cursor, 0), len(options)-1)
		start := max(cursor-room+1, 0)
		end := min(start+room, len(options))
		for i := start; i < end; i++ {
			label := ui.Pad(a.pickerLabel(options[i]), max(content-2-t.Row.GetHorizontalFrameSize(), 1))
			if i == cursor {
				lines = append(lines, t.SelRow.Render("> "+label))
			} else {
				lines = append(lines, t.Row.Render("  "+label))
			}
		}
		if len(options) > room {
			lines = append(lines, t.Muted.Render(fmt.Sprintf("%d–%d / %d 项", start+1, end, len(options))))
		}
	}
	lines = append(lines, "", footer)
	return placeCenter(t.Dialog.Width(inner).Render(strings.Join(lines, "\n")), a.width, a.height)
}

func (a *app) pickerLabel(value string) string {
	switch a.pickerFor {
	case pickerPolicySlot, pickerPolicyValue, pickerLogging:
		return menuLabels.get(value)
	case pickerFormChoice:
		switch a.form.fields[a.form.active].key {
		case "action", "direction", "family", "proto", "log", "routed":
			return menuLabels.get(value)
		}
	case pickerExtra, pickerStagingAction:
		if format, ok := strings.CutPrefix(value, "Apply "); ok {
			if count, ok := strings.CutSuffix(format, " staged change(s) atomically"); ok {
				return fmt.Sprintf("以原子操作应用 %s 项暂存更改", count)
			}
		}
		return menuLabels.get(value)
	}
	return value
}

func (a *app) inputView() string {
	in := a.input
	in.Title = a.lang.text(in.Title)
	in.Help = a.lang.text(in.Help)
	in.Model.Placeholder = a.lang.text(in.Model.Placeholder)
	return in.View(a.theme, a.width, a.height)
}

type menuCatalog map[string]string

func (m menuCatalog) get(key string) string {
	if text, ok := m[key]; ok {
		return text
	}
	return key
}

var menuLabels = menuCatalog{
	"as one nft transaction: all of them, or none":                                             "作为一笔 nft 事务全部应用，或全部不应用",
	"through iptables-restore --noflush: all of them or none, once for IPv4 and once for IPv6": "通过 iptables-restore --noflush 分别应用 IPv4 和 IPv6；每个地址族内要么全部应用，要么全部不应用",
	"incoming": "入站", "outgoing": "出站", "routed": "转发", "target": "区域目标", "input": "入站", "output": "出站", "forward": "转发",
	"accept": "接受 (accept)", "allow": "允许 (allow)", "deny": "禁止 (deny)", "drop": "丢弃 (drop)", "reject": "拒绝 (reject)", "limit": "限速 (limit)",
	"ACCEPT": "接受 (ACCEPT)", "DROP": "丢弃 (DROP)", "REJECT": "拒绝 (REJECT)", "default": "默认 (default)",
	"in": "入站 (in)", "out": "出站 (out)", "on": "启用 (on)", "off": "关闭 (off)", "low": "低 (low)", "medium": "中 (medium)", "high": "高 (high)", "full": "完整 (full)",
	"yes": "是 (yes)", "no": "否 (no)", "(none)": "不指定",
	"Add a member to an alias":                                "向别名集合添加成员",
	"Remove a member from an alias":                           "从别名集合移除成员",
	"Bind a source address to this zone":                      "将源地址绑定到当前区域",
	"Create inet tui, the table this tool owns":               "创建本工具管理的 inet tui 表",
	"Create an alias (a named set)":                           "创建别名（命名集合）",
	"Create the input, forward and output chains":             "创建 input、forward 和 output 链",
	"Create the prerouting and postrouting NAT chains":        "创建 prerouting 和 postrouting NAT 链",
	"Delete a chain of inet tui":                              "删除 inet tui 表中的链",
	"Forward a port to a host behind the router":              "将端口转发到路由器后方的主机",
	"Masquerade an interface (optionally one source network)": "在接口上启用地址伪装（可限定源网段）",
	"Move an interface to another zone":                       "将接口移到另一个区域",
	"Set the default zone":                                    "设置默认区域",
	"Turn masquerading off for this zone":                     "关闭当前区域的地址伪装",
	"Turn masquerading on for this zone":                      "启用当前区域的地址伪装",
	"Drop a staged change":                                    "移除一项暂存更改",
	"Discard every staged change":                             "丢弃全部暂存更改",
}
