# Typed tools

```go
type SearchInput struct {
    tools.BaseParams `json:"-"`
    Query string `json:"query" description:"Search keywords"`
    Limit *int   `json:"limit,omitempty"`
}
type SearchOutput struct {
    tools.BaseParams `json:"-"`
    Items []string `json:"items"`
}

search, err := tools.New("search", "Search content",
    func(ctx context.Context, in SearchInput) (SearchOutput, error) {
        return SearchOutput{Items: []string{in.Query}}, nil
    })
// Handle err, then pass search.Definition() to model.Request.Tools.
result, err := search.Execute(ctx, json.RawMessage(`{"query":"hello"}`))
// result is JSON suitable for string(result) in a tool message.
```

Input and output must be explicitly named struct types implementing `tools.Params`.
Embed `tools.BaseParams` with `json:"-"` in both types. Scalar, pointer, interface
and unnamed root types are rejected at construction. The constructor reflects and compiles its JSON Schema once.
Fields without `omitempty` (or `omitzero`) are required; optional pointers distinguish
missing values from zero. The `description` tag supplies field documentation;
`jsonschema_description` and supported invopop `jsonschema` constraints also work.
Unknown properties, missing fields, wrong types, and trailing JSON are rejected before
the callback runs. JSON Schema validation is followed by typed JSON decoding, which
also detects Go numeric overflow. Required does not imply nonempty; specify constraints
or perform semantic validation in the callback.

Supports nested structs, pointers, slices, arrays, strings, booleans and numeric types.
Recursive types, embedded fields, maps, interface fields, custom JSON codecs and the
`,string` encoding option are rejected at construction. Pointer fields are optional
via omission, not automatically nullable. Schema format annotations are not asserted.

Output must be a named parameter struct and JSON-serializable; it is encoded once after successful execution.
Output schema generation/validation and multimodal content blocks are not implemented.
`Definition` returns a copy of the cached JSON bytes. Model and tools share
`schema.ToolDefinition`; `model.ToolDefinition` remains an alias for compatibility.

Use `errors.Is` with the fixed errors in errors.go. Wrapped execution errors retain
the callback cause. Context cancellation is checked before validation and execution;
callbacks must honor ctx during work. Shared callbacks must support concurrent calls.
