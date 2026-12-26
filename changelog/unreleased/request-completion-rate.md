### English

- Request metric totals now include `completion_rate`, one definition shared by `/api/logs/stats` and `/api/logs/usage`: completed requests over the requests the client did not cancel. `success_rate` keeps its previous per-endpoint meaning, and `/api/logs/usage` totals now also report `ok`, `incomplete`, and `canceled` counts.

### 中文

- 请求统计新增 `completion_rate`，`/api/logs/stats` 与 `/api/logs/usage` 统一使用同一定义：成功完成的请求占未取消请求的比例。`success_rate` 保持各接口原有含义，`/api/logs/usage` 的 totals 同时新增 `ok`、`incomplete`、`canceled` 计数。
