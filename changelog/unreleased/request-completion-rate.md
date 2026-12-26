### English

- Account cards now expose a single More actions button and clearer quota values to keyboard and screen reader users.

- Backup cleanup now keeps the encrypted migration snapshot required at startup, so repeated updates no longer prevent the service from restarting.

- Adaptive routing now takes fresh, expiring credit balances into account. Model pool priorities are resolved once per candidate and pinned accounts use the existing account index.

- Request metric totals now include `completion_rate`, one definition shared by `/api/logs/stats` and `/api/logs/usage`: completed requests over the requests the client did not cancel. `success_rate` keeps its previous per-endpoint meaning, and `/api/logs/usage` totals now also report `ok`, `incomplete`, and `canceled` counts.

- OpenAI Chat streams now validate visible output, `finish_reason`, and `[DONE]` ordering, log terminal diagnostics, and briefly quarantine an incomplete account/model so client retries can use a healthy peer.

- The accounts and logs pages now ignore stale responses from overlapping refreshes, keep loading and polling state consistent, and avoid re-rendering unchanged account cards. Repeated log summary queries are coalesced, and slow stale-quota refreshes run in the background without delaying health checks.

### 中文

- 账号卡片的“更多操作”现在只有一个可聚焦按钮，额度文字对比度更高，读屏软件也能准确识别额度值。

- 清理旧备份时会保留启动校验所需的加密迁移快照，避免多次更新后服务无法重启。

- 自适应调度现在会考虑新鲜的临期积分余额。模型池每次选号只为每个候选计算一次优先级，指定账号直接使用现有索引。

- 请求统计新增 `completion_rate`，`/api/logs/stats` 与 `/api/logs/usage` 统一使用同一定义：成功完成的请求占未取消请求的比例。`success_rate` 保持各接口原有含义，`/api/logs/usage` 的 totals 同时新增 `ok`、`incomplete`、`canceled` 计数。

- OpenAI Chat 流现在校验有效输出、`finish_reason` 和 `[DONE]` 顺序，记录终止诊断，并短暂隔离中断的账号/模型，使客户端重试可转向可用线路。

- 账号页与日志页现在会忽略重叠刷新返回的过期响应，保持加载与轮询状态一致，并避免重绘未变化的账号卡片。同条件日志汇总查询会合并执行，过期的额度刷新在后台运行，不再拖延健康检查。
