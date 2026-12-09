# 供应商版本与反代项目审计（2026-12-09）

范围：cli2api 当前注册的 17 个供应商。版本以官方发布页、npm 包和官方 changelog 为准；GitHub 热度为 2026-12-09 的快照，star 数会继续变化。

## 一、版本对齐结果

已实际修改代码并跑通全量 `go test ./...` 的供应商：

| 供应商 | 原值 | 官方最新 | 处理 |
|---|---|---|---|
| Qoder | CLI 1.1.96 | CLI 1.1.108（2026-12-08） | 已更新 CosyVersion |
| Trae CN | 3.4.24 | 3.4.28（2026-11-30） | 已更新 IdeVersion；模型目录代码仍保留 20260811，避免目录从 21 个模型缩到 6 个 |
| CodeArts | 5.2.0 | 26.11.400（官方下载页） | 已更新 PluginVersion；部署后需用现有账号做一次刷新/对话冒烟，失败则回退 5.2.0 |
| Devin | 3000.10.21 | 3000.16.16（2026-12-03） | 已更新 ClientVersion |
| Command Code | 1.93.4 | 1.96.0（2026-12-07） | 已更新 PinnedCLIVersion |
| Kimi Code | 1.1.2 | CLI 2.4.0（2026-10-28） | 已更新 ClientVersion |
| Kiro | 1.4.236 | 1.6.42（2026-12-04） | 已更新 IDEVersion；AgentVersion 仍保留 0.66.102-hotfix.1 |

保留未动的供应商及原因：

| 供应商 | 当前值 | 官方情况 | 不动的理由 |
|---|---|---|---|
| WorkBuddy | CN 5.11.3 / Global 5.11.4，CLI 2.176.0 | 官方桌面仍是这两个版本；npm CLI 已到 2.190.0 | 单独把 CLI 升到 2.190.0 会和桌面 5.11.x 组成不存在的指纹，反而容易被风控；等官方桌面更新内置 CLI 再一起升 |
| QwenWork | 2.1.0 / build 26111906 | 消费端 2.1.0（2026-12-01）；企业旗舰版另为 2.4.0 | 当前适配的是消费端网关；旗舰版是不同客户端/端点，直接改 2.4.0 可能和 OAuth client 不匹配 |
| Meta (Muse) | muse-build 1.3.0 + 固定 build hash | 安装器已到 1.4.23 | ChatUserAgent 里带真实 build hash，不能只改版本号；没有抓到 1.4.23 的完整指纹前不动 |
| MiniMax Code | gateway app 0.7.2 / code 22201 | 桌面端 2.0 | 0.7.2/22201 和 gatewaySignature 是成套的签到签名参数，单独改会破坏签名 |
| FreeMilk | 2.4.0 | App Store 2.2.1 | 代码里的值已经比公开 App Store 新，保留 |
| Codex | 0.174.0 | 0.174.0 | 已是最新，不改 |
| Zhipu / DoubaoWork / OpenCode / Custom | 无客户端版本 pin | 官方 API 或凭证驱动 | 没有需要对齐的客户端身份 |

代码变更文件：

- `internal/providers/qoder/qauth/fingerprint.go`、`fingerprint_test.go`
- `internal/providers/trae/credential.go`
- `internal/providers/codearts/constants.go`
- `internal/providers/devin/constants.go`
- `internal/providers/command/constants.go`
- `internal/providers/kimi/constants.go`
- `internal/providers/kiro/constants.go`、`fingerprint_test.go`
- `changelog/unreleased/provider-identity-refresh-2026-12.md`

验证：

- `go test ./...` 全量通过
- `go build ./cmd/server` 通过

## 二、各供应商的反代项目

筛选维度：stars、最近提交时间、是否有 release、是否就是该产品的账号/订阅转 API。热度高但长期不更新的项目没有列入首选。

| 供应商 | 首选项目 | Stars | 最近更新 / Release | 备注 |
|---|---|---|---|---|
| WorkBuddy | [linguo2625469/workbuddy2api-panel](https://github.com/linguo2625469/workbuddy2api-panel) | 5118 | 2026-12-09 / v1.13.0 | WorkBuddy 生态里热度最高；基于原 Sliverkiss/workbuddy2api 的增强分支，带账号池和任务中心 |
| Codex | [james-6-23/codex2api](https://github.com/james-6-23/codex2api) | 2420 | 2026-12-09 / v3.2.8 | Go + Gin + React 的 Codex 反代与管理后台 |
| Kiro | [Quorinex/Kiro-Go](https://github.com/Quorinex/Kiro-Go) | 1207 | 2026-12-06 | Kiro 账号池转 OpenAI/Anthropic API，支持流式、自动续期、Web 面板 |
| Command Code | [MAXeaglet/commandcode-proxy](https://github.com/MAXeaglet/commandcode-proxy) | 810 | 2026-12-07 | Command Code API 反代，兼容 OpenAI 与 Anthropic 接口 |
| Qoder | [shuishuipingan/qoder2api-hub](https://github.com/shuishuipingan/qoder2api-hub) | 715 | 2026-12-08 / v1.10.7 | Qoder 国际/国内双区、多账号、COSY 签名、OAuth 设备授权、签到与看板 |
| Trae CN | [autumnsentiment/Trae2api-cn](https://github.com/autumnsentiment/Trae2api-cn) | 131 | 2026-12-07 / v1.0.11 | 纯 Trae CN 模型中继，Chat/Responses、工具调用、推理强度、多账号与签到 |
| CodeArts | [HITZY2002/codearts2api](https://github.com/HITZY2002/codearts2api) | 118 | 2026-12-08 | 华为云 CodeArts Agent 的 OpenAI 兼容代理，多账号轮转、token 续期、并发控制、WebUI |
| OpenCode | [jasonxu114514/opencode2api](https://github.com/jasonxu114514/opencode2api) | 1555 | 2026-12-09 | OpenCode Zen / Zen Go 的 OpenAI 与 Anthropic 兼容代理，支持 key/proxy 池 |
| Devin | [WncFht/devin2api](https://github.com/WncFht/devin2api) | 75 | 2026-11-29 / v0.18.0 | Devin 上游转 OpenAI Responses / Anthropic Messages；生态比 Kiro/Codex 小很多 |
| Kimi | [router-for-me/CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) | 60310 | 2026-12-09 / v8.1.18 | Kimi Code 订阅建议用这个通用网关；[chopper1026/kimi2api](https://github.com/chopper1026/kimi2api) 的 247 stars 是 Kimi 网页版，不是 Kimi Code 订阅 |
| Muse Code | [router-for-me/CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) | 60310 | 2026-12-09 / v8.1.18 | 明确支持 Muse Code 账号；不要拿 [czg86389-hub/muse2api](https://github.com/czg86389-hub/muse2api) 的 2028 stars 当 Muse Code，它是 muse.ai 的对话/图片/视频反代 |
| MiniMax Code | [juangchuank-ops/minimax2api](https://github.com/juangchuank-ops/minimax2api) | 26 | 2026-12-03 | 专门的 MiniMax Agent 网关；生态很弱；多供应商合集 [xu20060420fan-cell/workbuddy2api-trae-qoder-minimax-panel](https://github.com/xu20060420fan-cell/workbuddy2api-trae-qoder-minimax-panel) 161 stars 也覆盖 MiniMax |
| QwenWork | [jianhx189/qwenwork2api](https://github.com/jianhx189/qwenwork2api) | 8 | 2026-11-27 | 目前能找到的最完整的千问办公转 OpenAI 网关，但热度很低，适合自用验证 |
| Doubao Work | [yyydsz/doubao2api](https://github.com/yyydsz/doubao2api) | 47 | 2026-12-09 | 豆包工作模式转 OpenAI 网关；[wangchuxiaoji-oss/doubao2api](https://github.com/wangchuxiaoji-oss/doubao2api) 362 stars 是豆包网页版，不是工作模式 |
| FreeMilk | 暂无 | - | - | 没搜到可用的成熟反代项目，建议直接用官方凭证/API |
| Zhipu | 无需反代 | - | - | 官方 API Key 直连；没有账号订阅转 API 的需求 |
| Custom | 无需反代 | - | - | 本身就是一个自定义 endpoint，不经过反代 |

补充：

- 如果只想部署一个项目覆盖多个海外订阅，[router-for-me/CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) 是当前最稳的通用选择：60k stars、v8.1.18、2026-12-09 仍在更新，覆盖 Codex、Kimi Code、Muse Code、Devin、Claude Code、Gemini、Grok、Antigravity。
- [NextAgentX/qoder-trae-workbuddy-switch](https://github.com/NextAgentX/qoder-trae-workbuddy-switch)（532 stars）是 WorkBuddy/Trae/Qoder 的桌面账号切换与签到工具，也能“转 API”，但不是纯网关；如果你要的是账号管理而不是 API 服务，它更合适。
- 这些项目都要接触账号凭证，部署前至少看 license、最近 issue、是否把 token 落库；star 高不等于安全审计通过。
- WorkBuddy 还有 [misakano7545/workbuddy2api-panel](https://github.com/misakano7545/workbuddy2api-panel)（1799 stars）和 [niyouqianma/workbuddy2api-hub](https://github.com/niyouqianma/workbuddy2api-hub)（707 stars），都是同源增强分支，选择时看更新频率和 issue 响应即可。

## 三、cli2api 自身更新

- GitHub 最新 release 是 `v0.8.13`（2026-12-07）。
- 本地当前分支 `feat/custom-api-provider` 相对 `upstream/main`：领先 10 个提交，落后 6 个提交。
- 落后的 6 个提交里包含 v0.8.13 的归档、WorkBuddy Codex CLI 身份句修正、QwenWork 可花费额度展示、账号/模型冷却清除按钮等。建议合并，但当前工作区还有调度组修复、静态资源和本次供应商版本改动未提交，先提交或 stash 再合并，避免静态资源冲突。
- 没有比 v0.8.13 更新的 release；所以“更新 cli2api”主要是把这 6 个上游提交合进来，而不是追新版本号。
