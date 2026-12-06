# tui-firewall 简体中文样板 1.2.0+zhpreview5

`zhpreview5` 补译 iptables 自定义链、受管理链和只读表提示，以及实时日志后端限制说明。中文模式的长状态提示可按 F2 查看全文，用方向键滚动，按 Esc 返回。

非官方测试版，基于 https://github.com/tui-tools/tui-firewall/tree/v1.2.0 。上游 CONTRIBUTING.md 当前规定界面用英文；提交前应先与维护者讨论。

Debian 13 amd64：`sudo apt install ./tui-firewall-zh-preview_1.2.0+zhpreview5_amd64.deb`。此包不含维护脚本、服务或系统配置，命令名是 `tui-firewall-zh-preview`，不覆盖 `tui-firewall`。正式版和样板读取相同的上游配置位置，因此建议只用 `--demo` 测样板。

- 中文：`tui-firewall-zh-preview --lang zh-CN --demo=nftables`
- 英文：`tui-firewall-zh-preview --demo=nftables`
- `?` 帮助，`Esc` 返回，`a` 新增规则；填写端口后用 `Ctrl+S` 提交预览，`n` 取消，`q` 退出。
- 中文覆盖主界面主要文案、帮助、新增规则表单、常用二级菜单和部分确认说明。共享确认组件的按键说明和部分后端提示仍显示英文。
- 重点验证：窄窗口、字体和中英文命令预览一致性。`--demo` 使用内存规则，不触碰真实防火墙。
- 卸载：`sudo apt remove tui-firewall-zh-preview`。

## 一键安装

在 Debian 13 amd64 的 root 终端执行。下载的脚本可先用 `less install-zh-preview.sh` 查看；执行时会校验安装包的 SHA-256。

```sh
curl -fsSL -o install-zh-preview.sh https://raw.githubusercontent.com/avsba001/tui-firewall/chatbox/zh-cn-preview/install-zh-preview.sh && sh install-zh-preview.sh
```

## 构建与维护

Go 1.27.4；运行 `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags '-s -w -X main.version=1.2.0+zhpreview5' -o ../tui-firewall-zh-preview ./cmd/tui-firewall`。如需重打包，把二进制与此源码目录置于同一父目录，再运行 `node tui-firewall-1.2.0/package-preview.mjs`。

主要改动在 `cmd/tui-firewall/`，文案字典是 `ui_language.go`。语言影响展示，不改后端解析、构造和 JSON。Linux 目标 `go vet ./...` 及 Windows 上的新测试通过；Windows 上跳过五项依赖 Linux 路径语义的上游保存用例后其余测试通过。未在 Debian 13 实机安装运行。
