### English

- A non-stream `/v1/responses` request no longer generates the answer twice when the selected account cannot serve native Responses; the gateway falls back to the chat path with a single upstream generation.
- A `/v1/responses` request that cannot be converted to Anthropic Messages is no longer rejected when another account can serve it natively or through the chat form.
- The Responses to Anthropic non-stream bridge now stops at the route time budget and no longer cools an account for a slow request.

### 中文

- 非流式 `/v1/responses` 在选中账号不支持原生 Responses 时不再重复生成答案，网关改走 chat 路径并只产生一次上游生成。
- 无法转换为 Anthropic Messages 的 `/v1/responses` 请求，在其他账号可以原生或通过 chat 服务时不再被整体拒绝。
- Responses → Anthropic 非流式桥接现在受路由总时限约束，慢请求不再给账号加冷却。
