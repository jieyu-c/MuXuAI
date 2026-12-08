# 强类型工具

```go
type SearchInput struct {
    tools.BaseParams `json:"-"`
    Query string `json:"query" description:"搜索关键词"`
    Limit *int   `json:"limit,omitempty"`
}
type SearchOutput struct {
    tools.BaseParams `json:"-"`
    Items []string `json:"items"`
}

search, err := tools.New("search", "搜索内容",
    func(ctx context.Context, in SearchInput) (SearchOutput, error) {
        return SearchOutput{Items: []string{in.Query}}, nil
    })
// 处理 err 后，将 search.Definition() 传入 model.Request.Tools。
result, err := search.Execute(ctx, json.RawMessage(`{"query":"hello"}`))
// result 是 JSON，可通过 string(result) 用于工具消息。
```

输入和输出必须是显式命名、实现 `tools.Params` 的结构体类型，并且都应通过 `json:"-"` 嵌入 `tools.BaseParams`。
标量、指针、接口和未命名的根类型会在构造时被拒绝。构造函数通过反射生成 JSON Schema，并且只编译一次。
未标注 `omitempty`（或 `omitzero`）的字段为必填字段；可选指针用于区分字段缺失和零值。
`description` 标签用于提供字段说明，也支持 `jsonschema_description` 和 invopop 支持的 `jsonschema` 约束。
未知属性、缺失字段、类型错误和 JSON 后的多余内容均会在回调执行前被拒绝。
JSON Schema 校验后还会进行强类型 JSON 解码，以检测 Go 数值溢出。
必填不代表非空；请指定约束，或在回调中进行语义校验。

支持嵌套结构体、指针、切片、数组、字符串、布尔值和数值类型。
递归类型、嵌入字段、映射、接口字段、自定义 JSON 编解码器以及 `,string` 编码选项会在构造时被拒绝。
指针字段通过省略实现可选，并不自动允许 null。JSON Schema 的格式注解不会被强制校验。

输出必须是已命名的参数结构体且能够序列化为 JSON；执行成功后只编码一次。
目前尚未实现输出模式生成与校验，也不支持多模态内容块。
`Definition` 返回缓存 JSON 字节的副本。模型和工具共享 `schema.ToolDefinition`；`model.ToolDefinition` 作为别名保留，以兼容现有代码。

使用 `errors.Is` 匹配 `errors.go` 中预定义的错误。包装后的执行错误保留回调的原始错误。
校验和执行前会检查上下文是否已取消；回调在执行期间也必须响应 `ctx`。
共享回调必须支持并发调用。
