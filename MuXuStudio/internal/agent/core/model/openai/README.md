# OpenAI Chat Completions 适配器

使用官方 `github.com/openai/openai-go/v3` SDK 实现 `model.Model`，由 SDK 负责请求执行和 SSE 解码。
当前版本支持文本消息、函数工具、拒绝文本和 SSE 流式输出，不支持图片、音频、Responses API 和 JSON Schema 输出格式。

```go
m, err := openai.New(openai.Config{
    BaseURL: "https://api.openai.com/v1",
    APIKey: os.Getenv("OPENAI_API_KEY"),
    Model: "your-model-id",
    Timeout: 2 * time.Minute,
    Capabilities: openai.Capabilities{
        Streaming: true,
        Tools: true,
        StreamUsage: true,
    },
}, nil)
// 使用 m 前先处理 err。
```

`BaseURL` 是包含版本前缀的 API 根地址，请求时会追加 `/chat/completions`。
各项能力默认关闭，应根据所选服务端和模型的实际能力配置。
API 密钥为空时，可访问不需要认证的本地服务。切勿记录配置中的密钥等敏感信息。
注入的 HTTP 客户端会直接复用，不会被修改。`Config.Timeout` 覆盖包含流式输出在内的整个请求；值为零时，不会在客户端和调用方上下文之外额外设置超时。

`Generate(ctx, req)` 返回一条完整响应。`Stream(ctx, req)` 返回 `iter.Seq2[model.StreamEvent, error]`，每次遍历都会延迟发起一次新请求。
请顺序消费，且不要在遍历过程中修改请求。使用 `break` 会关闭响应体；取消 `ctx` 可中断阻塞中的网络读取。错误只会输出一次，随后迭代停止。不执行自动重试或协议回退。

文本和工具参数以增量形式输出，工具调用按索引累积。
SDK 迭代成功结束且已收到结束原因后，`EventCompleted` 才会携带完整响应。
SDK 不会暴露流是通过 `[DONE]` 还是正常 EOF 结束的。
即使已经输出部分文本，未收到结束原因就遇到 EOF 仍会视为错误。因长度限制而结束的响应保留 `FinishReason == "length"`。服务端未返回用量时，`Usage` 为 nil。
执行工具前，请根据自己的模式校验工具参数；适配器本身不会执行工具。

`MaxOutputTokens` 默认映射到 `max_completion_tokens`。仅在服务端要求旧字段时，将 `TokenLimitField` 设置为 `max_tokens`。
未设置的可选参数会被省略，显式设置为零的温度值会保留。不受支持的模型参数由服务端报错，不会被静默移除。

使用 `errors.As(err, &apiError)` 和 `*openai.Error` 可检查 HTTP 状态码、请求 ID、服务端错误代码、类型、消息以及原始 SDK 错误 JSON。
`Unwrap` 保留 SDK 错误。`Error()` 有意不包含响应体和消息；显式记录这些字段可能泄露敏感输入。

协议参考：[Chat Completions API](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create)。
