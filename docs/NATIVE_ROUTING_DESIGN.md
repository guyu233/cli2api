# 目录优先 + 映射覆盖的原生模型路由设计

状态：Phase 0、Phase 1 已落地；Phase 2 的账号覆盖状态、别名保存警告和模型池“逻辑模型 / 目录模型”标识已落地；Phase 3 已为 custom 的 Chat、Anthropic Messages（流式与非流式）和 WorkBuddy 的 Chat 落地原生直通，其他同协议 adapter 按能力接口逐步接入；Phase 4 只完成候选扫描单遍优化，完整 offer 列表仍待迁移。映射表可以保留；目标是让映射**覆盖完整、可校验、可回退**，而不是为了“零表”把成熟项目已经验证的做法拆掉。

## 一、先说结论

映射不是问题，**覆盖不全是问题**。成熟项目（New API、Bifrost、CLIProxyAPI）都没有拒绝映射，而是把映射放在“渠道/账号”这一层，并用模型目录、渠道测试和 fallback 保证覆盖。cli2api 应该按同样的结构走：

- **目录是主事实**：每个账号从 provider `Models` 拉到的原生模型，默认就以自己的 ID 进入公共模型列表；不需要为“同名模型”再手工建一条映射。
- **映射是显式覆盖**：别名用于“客户端名字 ≠ 上游原生名”的场景；聚合成员用于“一个逻辑模型要指定多个 provider/region/账号”的场景。两者保留，但只在覆盖项上生效。
- **覆盖可校验**：每次目录刷新都对账，别名目标缺失、受限模型缺失、账号目录为空都要有明确状态，而不是悄悄从 `/v1/models` 消失。
- **请求可兜底**：请求的名字不在映射里时，先按精确原生 ID 在目录里找；再按账号目录做 lazy resolve；仍找不到才返回 `model_not_found`，并带上覆盖诊断。

这样既能用映射补齐特殊模型，又不会因为映射表漏了一条就整条路由不可用。

## 二、当前根因（按影响排序）

### 1. 重试预算把故障转移截断在 4 个账号

`internal/executor/chat.go` 原默认 `MaxAttempts=4`，`internal/config/config.go` 原默认 `QODER_MAX_RETRY_ACCOUNTS=4`，并且上限 64。候选账号有 10 个时，第 5 个以后永远不会被尝试。表现就是“所有账号都还有额度，但请求已经失败”。

**已修**：0 表示穷尽所有候选，正数才是显式上限；单请求安全上限 256。新增 6 账号测试，前 5 个 429、第 6 个成功，断言 6 次都被尝试。

### 2. 传输层失败被当成终止错误

`internal/executor/error.go` 原先把 dial/TLS/连接重置标成 `Failover=false`。一个账号的出入口代理坏了，请求直接 502，不会试下一个账号。

**已修**：传输失败 `Failover=true`、`Cooldown=0`。它不冷却账号，但会让请求继续走完其余账号；全部失败才返回 `upstream_unreachable`。

### 3. 流式/非流式超时曾经分散在各 provider 里

`internal/providers/custom/client.go` 原 `http.Client{Timeout: 0}`，`doChat` 直接 `client.Do`；`workbuddy`、`qoder` 各自还有一套首字节定时器和 `cancelOnCloseBody`。上游不回响应头、或者回了头后不再吐字节，请求会一直挂着；三套实现还各自带着不同的默认值和一个“定时器刚好在响应头到达时触发、把已成功 body cancel 掉”的竞态。

**已根治**：超时收口到 `internal/providers/stream.go` 的统一流安全层，所有 in-process 与 worker 尝试共享同一套策略：

- `HeadDeadline` / `DoWithFirstByteTimeout`：统一等响应头，状态机保证已到达的 body 不会被超时定时器误 cancel；
- `IdleBody`：流内无字节才超时，每收到一次数据就重置，长思考/慢输出不会被切断；
- `ErrNonStreamTimeout`：非流式整体超时，和首字节、流空闲分开；
- 默认值统一为 `CLI2API_STREAM_TTFB_MS` 90s、`CLI2API_STREAM_IDLE_MS` 90s、`CLI2API_NONSTREAM_TIMEOUT_MS` 15m；`QODER_STREAM_TTFB_MS`、`WORKBUDDY_STREAM_TTFB_MS`、`CLI2API_CUSTOM_*` 仅作为显式覆盖保留，未设置时跟随全局策略，不再各自漂移；
- executor 的 in-process/worker 流式 attempt 共享同一个首包预算，`probeStreamBody` 连“已返回 200 但迟迟没有首个 SSE 帧”也纳入超时；
- `requestContextDone` 只在父 context 真的结束且错误属于该 context 时判定客户端取消，单次 attempt 的 deadline 不再冒充取消；
- `ErrStreamIdle` / `ErrNonStreamTimeout` 都归为可故障转移的上游不可用，并记录对应 cooldown。

provider 内部的同名薄包装已删除或改为直接委托共享实现；`qoder` 只保留 worker 专属的 `TransportError` 包装，不再保留第二套定时器。

### 4. 工具名没有统一清洗

CodeArts InferHub 对 function name 只接受 `[a-zA-Z0-9_-]`，遇到 `foo.bar`、`foo/bar`、`foo:bar` 直接 400，最终被包成 11133。原 `internal/translate/tools.go` 只处理 namespace/custom，没有做字符集清洗。

**已修**：网关入口统一把工具名改成可移植字符集（最长 64），保留 request-local 反向映射；非流式 Chat、Chat 流、Anthropic 流都会把名字还原成客户端声明的原名。反向映射不落库、不进日志、不发给上游。

### 5. 两套人工映射表

- `accounts.Account.ModelAliases`（`internal/accounts/types.go`）+ `account_model_aliases` 表（`internal/store/migrations.go`）；
- `accounts.AggregationMember`（`internal/accounts/aggregation.go`）+ `aggregation_models` 表 + `AggregatePlan`（`internal/executor/aggregation_plan.go`）。

这两套表让“模型是什么”和“模型由谁服务”分离。结果：

- 同一模型在不同账号下名字不同，必须手工维护别名；
- 逻辑模型要手工挑选 provider/region/model；
- 账号目录刷新、模型下线、账号新增都要人工同步；
- 控制台保存多账号时容易把 provider 卡片拆开（之前修过的 `mergeAccountSeats` 只是补 UI，不是补数据模型）。

### 6. 三套公共协议都先变成 ChatRequest

`/v1/chat/completions`、`/v1/messages` 都先走 `translate.ChatRequest`，只有 `/v1/responses` 在 adapter 实现 `NativeResponsesStreamer` 时保留原文。这条链路会丢 item 顺序、未知字段、reasoning 回放和 provider 原生工具语义；然后每个 adapter 再按自己的协议重建一遍。

**已部分根治**：原始请求统一成 `executor.RawRequest{Protocol, Body}` 一个信封；custom 的 OpenAI Chat 流式、非流式以及 Anthropic Messages 已能直接转发原文，WorkBuddy 的 OpenAI Chat 流式也已接入。非流式原生回写只改公开 `model` 和可移植工具名，保留 usage、logprobs、service_tier 和 provider 私有字段；流式错误在未提交响应时故障转移，已提交后补结构化 error + `[DONE]` 正常终止，不再 panic 断连接。其余同协议 provider 继续按能力接口逐步接入，未接入时自动回退到翻译路径。

### 7. 路由算法在每个候选上重复扫描

`Pool.PickRoute` 每次从全部 `Item` 里过滤，`itemHasModel` 再遍历账号模型列表；`attemptsFor` 先数一遍，`pick` 再扫一遍，`failover` 再重新扫。账号和模型多时，复杂度接近 `O(accounts × models × attempts)`。这在个人规模不致命，但它让“全账号故障转移”变慢，也让会话粘性/冷却判断分散在多个循环里。

## 三、目标架构：目录优先，映射只做覆盖

### 3.1 目录是主事实，映射是覆盖层

```go
type ModelEntry struct {
    ID           string          // 公开 ID：默认等于上游原生 ID，别名时才是覆盖名
    DisplayName  string
    Capabilities CapabilitySet   // 取所有 Offer 的交集，不凭空放大
    Offers       []ModelOffer    // 所有能服务它的账号
    AliasOf      string          // 非空表示这是账号别名产生的公共 ID
}

type ModelOffer struct {
    AccountID  string
    Provider   string
    Region     string
    NativeID   string            // 目录里报告的 native id / mapped_key
    Priority   int               // 账号策略，不是模型映射
    Weight     int
    Health     HealthState
}
```

关键点：

- **默认身份映射**：目录里的每个 native model 自动成为一个 `ModelEntry`。客户端用原生 ID 就能路由，不需要先在别名表里登记。
- **别名是覆盖**：`ModelAliases` 仍保留，但只在“公开名与原生名不同”时写；别名指向的目标必须在账号 `Models`、`ProvenModels` 或当前目录里至少一处存在，否则标记为 dangling。
- **聚合成员是策略覆盖**：`AggregationMember` 仍保留，用来把一个逻辑模型绑定到多个 provider/region/model，或指定 priority/weight。普通同名模型不需要聚合表，直接由目录的 `Offers` 合并。
- **能力取交集**：只要某个 Offer 不支持图片/工具/某 reasoning level，这个能力就不向客户端宣称；请求进来时再用能力过滤 Offer。
- `Priority`、`Weight`、`MaxInFlight`、`CreditFloor` 仍然是账号策略，放在账号行/供应商策略里；它们回答“先选谁”，不回答“这个名字对应哪个模型”。

### 3.2 目录构建与覆盖对账

```text
provider Models(account) ──┐
provider Models(account) ──┼─→ normalize(native id, capabilities)
provider Models(account) ──┘        │
                                    ├─→ ModelEntry{ID, offers[]}
                                    ├─→ alias overrides（仅覆盖项）
                                    └─→ atomic snapshot
```

- 每个 provider 的 `Models` 是主数据源；目录刷新只替换不可变快照，不在请求路径查 DB。
- 每次刷新做一次 coverage reconcile：
  - `Models` 更新为本次目录；`ProvenModels` 保留，曾经成功服务过的模型不从列表里消失；
  - 别名目标在 `Models`/`ProvenModels`/目录三者中至少一个存在，否则标记 `dangling_alias`，不静默删除；
  - `EnabledModels` 只做限制，不自动扩大；受限列表里已经不在目录中的项标记 `missing_enabled`，供控制台提示；
  - 账号目录为空、provider 拉取失败、目录过期都进入 `CoverageReport`，让 `/v1/models` 的“少了一条”变成可解释状态。
- `/v1/models`、路由、控制台模型选择器、成本/额度展示全部读同一份快照；别名条目带 `alias_of`，聚合条目带 `owned_by=aggregate`。
- 目录失败保留上一版快照；新增账号只影响 offer 集合，不影响模型 ID。

### 3.3 请求解析顺序

```text
1. 完全匹配：model == 目录里的 public ID
2. 显式覆盖：model 命中账号 ModelAliases / 聚合成员
3. 原生兜底：model == 某个账号的 native catalog ID
4. 懒加载：目录没有时，触发一次目标账号的 Models 刷新再匹配
5. 失败：model_not_found + 覆盖诊断（哪些账号有/没有、哪些别名 dangling）
```

这个顺序保证“映射漏了”不会直接把请求判死：只要上游目录里有这个原生 ID，第 1/3 步就能路由；只有映射和目录都没有，才真正返回模型不存在。

### 3.4 请求链路

```text
client protocol
   │
   ├─ /v1/chat/completions ── raw Chat body ──┐
   ├─ /v1/messages         ── raw Messages ───┼─→ RequestEnvelope
   └─ /v1/responses        ── raw Responses ──┘
                                                │
                          model = envelope.model │
                                                ▼
                     catalog.resolve(model) → ordered offers
                                                │
                     executor attempt loop over every offer
                                                │
                     adapter.build(offer, envelope)
                                                │
                     upstream SSE / JSON ──→ relay in client protocol
```

- `RequestEnvelope` 保留原始 body、协议、stream、model、tool-name 反向映射。它不强制把三种协议压成同一种结构。
- adapter 声明 `Wire`（OpenAI Chat / Anthropic / Responses / 私有 RPC）和 `Native` 能力。同协议入口优先原文转发；跨协议才翻译。
- 翻译只发生在“协议确实不同”的边界，且只做一次；`ChatRequest` 从“唯一中间表示”降级为“跨协议兼容表示”。
- tool name 清洗/还原在入口做一次，所有 adapter 共用；provider 不再各自维护名字规则。

### 3.5 选号算法

一次请求只解析一次目录，得到有序 offer 列表：

1. 过滤：provider 授权、region、模型能力、账号 ready、配额/信用下限、并发上限、冷却。
2. 排序：会话粘性绑定优先；然后 priority 升序；同 priority 按 smooth weighted round-robin；同权重按最近最少使用。
3. 尝试：按序取 offer；失败则标记本次请求已试，不修改共享快照；成功则绑定会话。
4. 终止：成功、客户端取消、或 `Failover=false`（请求本身非法/不支持）；否则继续到列表末尾。
5. 全部失败：返回最后一个可归因错误 + 尝试次数 + 每个账号的简短原因，而不是“no accounts”。

这取代了“每次 pick 重新扫全池”的做法：候选列表在请求开始时算一次，后续 failover 只移动索引。

### 3.6 错误与冷却

| 错误 | 是否换号 | 是否冷却 | 说明 |
|---|---|---|---|
| invalid_request / 400 参数 | 否 | 否 | 换号也一样，直接返回 |
| canceled / 客户端断开 | 否 | 否 | 不污染账号 |
| auth 401/403 | 是 | 账号级 | 凭证问题，换号可能有效 |
| quota / 余额 | 是 | 账号或模型级 | 免费模型不因额度被过滤 |
| rate_limit 429 | 是 | 按 Retry-After/退避 | 单模型限流不拖累同账号其他模型 |
| 5xx / 上游不可用 | 是 | 短冷却 | 连续失败升级退避 |
| transport / TLS / 连接重置 | 是 | 不冷却 | 可能只是该账号出口坏了 |
| first-byte / stream idle timeout | 是 | 短冷却 | 上游挂起，不是客户端取消 |
| unsupported capability | 否 | 否 | 协议/能力不匹配，换号无意义 |

## 四、和成熟项目对照

- **New API**（`QuantumNous/new-api`，53k★，2026-12-09 仍活跃）：渠道 + 模型映射是核心配置，README 明确写了“Configure model mappings, channel priorities and weights, retries, channel affinity”。它证明映射本身不是问题，关键是渠道测试、模型清单和优先级/权重把覆盖做完整。可以借鉴它的“渠道模型清单 + 映射 + 测试”三件套。
- **Bifrost**（`maximhq/bifrost`，10k★，2026-12-08 更新）：Go 高性能网关，公开描述强调 23+ provider、single OpenAI-compatible API、automatic fallbacks、load balancing、zero-config。它的 provider registry + 请求级 fallback 链是选号层的参考，映射仍然存在但更偏 provider 配置。
- **CLIProxyAPI**（`router-for-me/CLIProxyAPI`，60k★，2026-12-09 更新）：账号文件池 + 模型目录 + OpenAI/Claude/Gemini 兼容入口。它更接近“账号池 + 目录路由”，可以借鉴它的账号发现和模型清单自动汇总。
- **LiteLLM**：`model_list` 把 public model 映射到 provider/model，配置化程度高；它的 fallback/预算语义值得参考，映射表本身也可以接受。
- **TensorZero**：function/variant 路由，强调可观测与实验；路由策略是配置对象。可以借鉴“策略与目录分离”。

结论：**成熟项目都用映射，但都不是只靠人工映射**。共同点是：目录/渠道测试保证覆盖，映射只处理差异，fallback 保证请求不会因为一条映射漏了就整体失败。这正好对应本次方向：保留映射，补齐覆盖对账和兜底解析。

## 五、迁移路径（不破坏现有配置）

### Phase 0：已落地

- 全账号故障转移（默认 0 = 穷尽）。
- transport 失败参与 failover、不冷却。
- 统一流安全层：共享 `HeadDeadline` / `IdleBody`，全局 TTFB/空闲/非流式超时，provider 不再各写一套。
- 流式错误不再 panic 断连接；未提交时可故障转移，已提交后补 error event 与 `[DONE]` 正常终止。
- request-context 取消判定与单次 attempt deadline 分离。
- 工具名入口清洗 + 响应还原。
- `/v1/models` 增加 `EnsureProvenModels`：账号曾经成功服务、但最新目录快照缺失的模型仍会出现在模型列表，别名指向这种模型时也不会被 `ExpandModelAliases` 丢掉。
- 原始请求统一为 `RawRequest` 信封；custom Chat 流式/非流式、custom Anthropic Messages、WorkBuddy Chat 流式原生直通；原生非流式回写保留未知字段并补回公开 model/usage。
- provider adapter panic 被隔离为单次账号失败，可继续 failover，不再让整个 HTTP 处理链断掉。

### Phase 1：目录覆盖对账（保留映射）

- 新增 `CoverageReport`：每次目录刷新对每个账号检查 `Models`、`ProvenModels`、`EnabledModels`、`ModelAliases`，输出 `dangling_alias`、`missing_enabled`、`empty_catalog`、`stale_catalog`。
- `/v1/models` 先按目录/账号模型汇总，再展开别名，再按 identity/aggregation 过滤；同一个 public ID 合并成一条，不再出现 provider 重复条目。
- 路由增加“原生兜底”：别名未命中时按 canonical ID 在目录里匹配；目录没命中时触发一次目标账号 `Models` 刷新再匹配。
- `Aggregation` 仍按现有配置生效；普通同名模型不需要聚合也能被目录合并为候选组。

### Phase 2：控制台显性化覆盖

- 账号/供应商卡片显示覆盖状态：目录模型数、已启用数、悬空别名数、最近目录刷新时间；保存时对 dangling alias 给出警告而不是静默丢弃。
- 模型池编辑器把“逻辑模型成员”和“普通目录模型”分开显示；前者是显式覆盖，后者是自动目录，不再让用户误以为每个模型都要手工加一遍。
- 保留 `ModelAliases` 和 `AggregationMember` 的写路径；不做“停写/删表”。

### Phase 3：原生协议

- `providers.Adapter` 增加 `NativeChat` / `NativeChatNonStream` / `NativeAnthropic` / `NativeAnthropicNonStream` 可选接口；同协议入口直接转发原文。
- `ChatRequest` 只保留给跨协议 provider；`NativeResponses` 已有实现继续用。
- 统一 `RawRequest` 信封，把 raw body、协议、stream、tool-name map 放在一个请求对象里；旧的两个 raw context key 已收敛。
- 已接入：“custom Chat 流式/非流式、custom Anthropic Messages、WorkBuddy Chat 流式”；其余 provider 未实现能力接口时自动回退，不影响现有路由。

### Phase 4：清理冗余

- 不删除 `account_model_aliases` 或 `aggregation_models`；只删除已经不再被读取的重复派生字段/重复索引。
- 把 `Pool` 的选号逻辑收敛到目录 offer 列表，`PickRoute` 只作为目录快照的查询入口。
- 对“目录已经能自动覆盖”的默认别名不再自动写入；只保留用户显式创建的覆盖项。

## 六、风险与边界

- **映射可以保留，但不能成为唯一发现路径**：目录原生 ID 必须始终可路由；别名只处理“客户端名 ≠ 原生名”。
- **不能把“目录推导”变成“隐式映射表”**：如果一个 provider 的 native ID 与公开 ID 不同，差异必须来自 provider 自己的 catalog 字段（如 Qoder `mapped_key`），不能由控制台手工填。
- **同名不同能力的模型**：公开能力取交集会导致某些模型被降级；这是正确行为，不能为了“看起来支持”而放大能力。
- **旧配置兼容**：Phase 1 只加覆盖对账和兜底解析，不改现有表结构；Phase 2 只加控制台提示；不删除任何现有映射。
- **全账号尝试的代价**：只对 `Failover=true` 的错误穷尽；invalid_request/canceled 立即停止。否则一个坏请求会打满所有账号。
- **流式不能中途换号**：一旦响应头/首个 token 已写给客户端，后续失败只能记录冷却，不能拼接第二个上游。现有 `ObserveStreamFailure` 已按这个边界处理。

## 七、验收标准

1. 目录里的每个 native 模型都能直接用原生 ID 路由；不需要先建别名。
2. 别名目标缺失时，`CoverageReport` 标记 `dangling_alias`；`/v1/models` 仍保留同一原生模型的原生条目，不因别名缺失而整条消失。
3. 同一个 public ID 只出现在 `/v1/models` 一次；账号增减只改变 offer，不改变模型 ID。
4. 同一个模型有 N 个可服务账号时，前 N-1 个返回可重试错误、第 N 个成功，请求成功且 attempt_count=N。
5. 所有 N 个账号都返回不可重试错误时，attempt_count 等于实际尝试数，响应保留最后一次原因。
6. 所有 N 个账号都返回 transport/timeout 时，请求最终返回 `upstream_unreachable`/`first_byte_timeout`，没有账号被误冷却。
7. 工具名 `foo.bar` 经网关后上游收到 `foo_bar`，客户端响应仍看到 `foo.bar`。
8. `/v1/chat/completions`、`/v1/messages`、`/v1/responses` 在同协议 provider 上不经过有损重建。
9. 目录刷新期间请求使用旧快照，不出现半新半旧的候选集；刷新失败时保留上一版并显示 `stale_catalog`。
