package main

import (
	"slices"

	"github.com/tui-tools/tui-kit/ui"
)

// uiLanguage changes presentation only; the zero value renders English.
type uiLanguage string

const chinese uiLanguage = "zh-CN"

func (l uiLanguage) text(english string) string {
	if l == chinese {
		if translated, ok := simplifiedChinese[english]; ok {
			return translated
		}
	}
	return english
}

func (l uiLanguage) hints(hints []ui.KeyHint) []ui.KeyHint {
	if l != chinese {
		return hints
	}
	out := slices.Clone(hints)
	for i := range out {
		out[i].Desc = l.text(out[i].Desc)
	}
	return out
}

// localized copies display fields; rule values, option tokens and field keys
// are untouched and remain in the original form used for submission.
func (f ruleForm) localized(l uiLanguage) ruleForm {
	if l != chinese || f.title != "Add rule" {
		return f
	}
	f.lang = l
	f.title = l.text(f.title)
	f.fields = slices.Clone(f.fields)
	for i := range f.fields {
		field := &f.fields[i]
		field.label = l.text(field.label)
		field.help = l.text(field.help)
		field.input.Placeholder = l.text(field.input.Placeholder)
	}
	return f
}

var simplifiedChinese = map[string]string{
	"this backend has no default policies":              "当前视图没有可修改的默认策略。",
	"this backend does not expose logging levels":       "当前后端不提供可调整的日志等级。",
	"this backend has no actions beyond the keys above": "当前后端没有其他操作，请使用上方快捷键。",
	nftLiveLogOnly: "实时防火墙日志仅支持 nftables，显示由 log 规则写入的内核日志。",
	"Matches any column. Empty clears the filter.": "匹配任意列，留空可清除筛选。",
	"Apply the staged batch":                       "应用暂存的更改",
	"Chain":                                        "选择链或视图", "Zone": "区域", "Default policy to change": "选择要更改的默认策略", "Logging": "日志等级", "Log denied": "拒绝日志",
	"Staged changes": "暂存更改", "Drop which staged change": "选择要移除的暂存更改",
	"Filter rules": "筛选规则", "port, address, comment…": "端口、地址、备注…",
	"Alias name": "别名名称", "Alias": "别名", "Chain to delete": "选择要删除的链", "Host to forward to": "转发目标主机", "Incoming interface": "入接口", "Interface": "接口",
	"Member": "成员", "Port on that host": "目标主机端口", "Port on this machine": "本机端口", "What it holds": "集合元素类型", "why this alias exists": "填写别名用途", "the value to remove": "要移除的成员",
	"tui-firewall — keys":                                                     "tui-firewall — 快捷键",
	"reading the firewall…":                                                   "正在读取防火墙…",
	"could not read the firewall — see the message below":                     "无法读取防火墙，请查看下方消息",
	"nothing is translated here — press x for masquerading and port forwards": "暂无 NAT 规则，按 x 管理地址伪装和端口转发",
	"no aliases yet — press x to create one":                                  "暂无别名，按 x 创建",
	"no rules yet — press a to add one":                                       "暂无规则，按 a 新增",
	"status":                                                                  "状态", "enabled": "已启用", "disabled": "已停用",
	"disabled, rules apply once enabled": "已停用；启用后规则才生效",
	"logging":                            "日志", "log-denied": "拒绝日志",
	"ACTION": "动作", "STATE": "状态", "KIND": "类型", "DIR": "向",
	"TO": "目标", "FROM": "来源", "WHERE": "位置", "COMMENT": "备注",
	"IN": "入接口", "OUT": "出接口", "PROTO": "协议", "PORT": "端口",
	"TRANSLATED TO": "转换目标", "COUNTER": "计数", "NAME": "名称",
	"HOLDS": "元素类型", "MEMBERS": "成员数", "USED BY": "引用数",
	"TABLE": "表", "CONTENTS": "内容", "SOURCE": "来源", "DESTINATION": "目标",
	"LOG": "记",
	"add": "新增", "delete": "删除", "enable/disable": "启停", "view": "切换视图",
	"reload": "重载", "policies": "策略", "log rule": "规则日志", "live log": "实时日志",
	"edit": "编辑", "disable": "停用", "save": "保存", "persist": "持久化", "actions": "操作",
	"keep": "保留更改", "stage": "暂存", "staging on": "正在暂存", "apply": "应用",
	"filter": "筛选", "help": "帮助", "quit": "退出",
	"move the selection":            "移动选中项",
	"first / last rule":             "首条 / 末条规则",
	"scroll a page":                 "按页滚动",
	"filter the rules (esc clears)": "筛选规则（Esc 清除）",
	"add a rule":                    "新增规则",
	"edit the selected rule in place, keeping its handle and position (nftables)":   "就地编辑所选规则，保留句柄和位置（nftables）",
	"move the selected rule up / down, as one atomic transaction (nftables)":        "以原子事务上移 / 下移所选规则（nftables）",
	"disable or enable the selected rule, keeping its spec and position (nftables)": "停用或启用所选规则，保留规则定义和位置（nftables）",
	"delete the selected rule":                                                           "删除所选规则",
	"enable or disable the firewall (ufw)":                                               "启用或停用防火墙（ufw）",
	"reload the firewall":                                                                "重新加载防火墙",
	"change a default policy or a zone target":                                           "更改默认策略或区域目标",
	"change the logging level or log-denied value (ufw, firewalld)":                      "更改日志等级或 log-denied 设置（ufw、firewalld）",
	"toggle logging on the selected rule (nftables)":                                     "切换所选规则的日志记录（nftables）",
	"watch the live firewall log of the logged rules (nftables)":                         "查看已启用日志的规则的实时日志（nftables）",
	"actions this backend offers beyond these keys":                                      "查看当前后端提供的其他操作",
	"previous / next group (multi-group backends)":                                       "上一组 / 下一组（支持多组的后端）",
	"pick a group: a firewalld zone, an nftables or iptables chain, NAT, aliases":        "选择分组：firewalld 区域、nftables 或 iptables 链、NAT、别名",
	"reload the view from the firewall":                                                  "重新读取防火墙并刷新界面",
	"toggle staging: collect changes instead of applying them (nftables, iptables)":      "切换暂存模式：收集更改而不立即应用（nftables、iptables）",
	"review and apply the staged changes as one atomic transaction":                      "审阅暂存的更改，并以单个原子事务应用",
	"keep an applied batch before its rollback timer fires":                              "在回滚倒计时结束前确认保留已应用的更改",
	"save the tool's own table to a file loaded on boot, with a diff preview (nftables)": "预览差异并将本工具管理的表保存到开机加载的文件（nftables）",
	"persist the running rules to rules.v4/v6 with a diff preview (iptables)":            "预览差异并将运行中的规则保存到 rules.v4/v6（iptables）",
	"this help": "打开本帮助",
	"every change is previewed and confirmed first": "执行更改前会先显示预览并请求确认",
	"Add rule": "新增规则", "Action": "动作", "Direction": "方向", "Profile": "应用配置", "Service": "服务",
	"Port(s)": "端口", "Protocol": "协议", "From": "来源", "To": "目标", "ICMP type": "ICMP 类型",
	"In iface": "入接口", "Out iface": "出接口", "Conn. state": "连接状态", "Family": "地址族",
	"Log matches": "记录匹配", "Comment": "备注", "Routed": "转发规则", "Insert at": "插入位置",
	"Leave empty to let the backend decide.":             "留空由后端决定。",
	"Replaces port and protocol.":                        "替代端口和协议设置。",
	"Only used when the protocol is icmp or icmpv6.":     "仅在协议为 icmp 或 icmpv6 时使用。",
	"established,related is the stateful default.":       "有状态匹配的默认值为 established,related。",
	"Leave empty to take the family from the addresses.": "留空时根据地址判断地址族。",
	"Logs packets this rule matches, rate-limited.":      "记录匹配此规则的数据包，并限制日志速率。",
	"A forwarding rule (ufw route).":                     "转发规则（ufw route）。",
	"22, 80,443 or 2000:2100":                            "22, 80,443 或 2000:2100",
	"echo-request, echo-reply (icmp only)":               "如 echo-request, echo-reply",
	"lan0, wan0 — the interface it arrives on":           "流量进入的接口，如 lan0",
	"wan0 — the interface it leaves on":                  "流量离开的接口，如 wan0",
	"why this rule exists":                               "填写规则用途",
	"empty appends to the end":                           "留空则追加到末尾",
	"next":                                               "下一项", "change": "切换", "pick": "选择", "submit": "提交预览", "cancel": "取消",
	"The firewall will be changed as follows.":        "确认后将按下方预览更改防火墙。",
	"staged: %s  ·  %d pending, S to review or apply": "已暂存：%s  ·  %d 项待应用，按 S 审阅或应用",
	"staging is only available on the nftables and iptables backends, which can snapshot their rules to roll a batch back": "仅 nftables 和 iptables 支持暂存，这两个后端可通过规则快照回滚一批更改",
	"an applied batch is waiting: press k to keep it, or let it revert":                                                    "已应用的更改正在等待确认：按 k 保留，否则将自动回滚",
	"staging on: changes are collected, not applied  ·  %d pending":                                                        "已开启暂存：更改只暂存，不立即应用  ·  %d 项待应用",
	"staging off: changes apply immediately again":                                                                         "已关闭暂存：后续更改确认后直接应用",
	"this backend has no staging":                                                                                          "当前后端不支持暂存",
	"the applied batch is waiting: press k to keep it before staging more":                                                 "请先按 k 保留已应用的更改，再暂存新更改",
	"nothing is staged — press s to turn staging on, then add changes":                                                     "没有暂存的更改，请先按 s 开启暂存，再添加更改",
	"the staged changes were discarded":                                                                                    "已丢弃所有暂存的更改",
	"nothing is staged":                                                                                                    "没有暂存的更改",
	"dropped a staged change  ·  %d pending":                                                                               "已移除一项暂存更改  ·  %d 项待应用",
	"applied — press k to keep, or it reverts in %s":                                                                       "已应用：按 k 保留，否则将在 %s 后回滚",
	"kept: the applied changes stay in place":                                                                              "已确认保留：应用的更改将继续生效",
	"no keep within the window — restoring the snapshot to protect access":                                                 "超时未确认保留，正在恢复快照以保护连接",
	"staging":           "暂存",
	"awaiting keep (k)": "待确认保留（k）",
	"on, %d pending":    "已开启，%d 项待应用",
	"%d pending":        "%d 项待应用",
}
