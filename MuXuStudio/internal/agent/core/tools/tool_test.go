package tools

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"testing"
)

type searchInput struct {
	BaseParams `json:"-"`
	Query      string `json:"query" description:"搜索关键词"`
	Limit      *int   `json:"limit,omitempty"`
	Filter     struct {
		Enabled bool `json:"enabled"`
	} `json:"filter"`
	Tags []string `json:"tags,omitempty"`
}
type searchOutput struct {
	BaseParams `json:"-"`
	Total      int `json:"total"`
}

func TestTypedTool(t *testing.T) {
	called := 0
	tool, err := New("search", "搜索", func(ctx context.Context, in searchInput) (searchOutput, error) {
		called++
		if in.Query != "hello" || in.Limit != nil || in.Filter.Enabled {
			t.Error(in)
		}
		return searchOutput{Total: 3}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	def := tool.Definition()
	var s map[string]any
	if err = json.Unmarshal(def.Parameters, &s); err != nil {
		t.Fatal(err)
	}
	props := s["properties"].(map[string]any)
	if props["query"].(map[string]any)["description"] != "搜索关键词" || s["additionalProperties"] != false {
		t.Fatal(s)
	}
	def.Parameters[0] = 'x'
	if !json.Valid(tool.Definition().Parameters) {
		t.Fatal("definition is mutable")
	}
	output, err := tool.Execute(context.Background(), json.RawMessage(`{"query":"hello","filter":{"enabled":false}}`))
	if err != nil || string(output) != `{"total":3}` || called != 1 {
		t.Fatalf("output=%s err=%v called=%d", output, err, called)
	}
	for _, args := range []string{`{}`, `null`, `[]`, `{"query":1,"filter":{"enabled":false}}`, `{"query":"hello","filter":{}}`, `{"query":"hello","filter":{"enabled":false},"extra":true}`, `{"query":"hello","filter":{"enabled":false},"limit":1.5}`, `{"query":"hello","filter":{"enabled":false}} {}`} {
		_, err = tool.Execute(context.Background(), json.RawMessage(args))
		if !errors.Is(err, ErrInvalidArguments) {
			t.Errorf("%s: %v", args, err)
		}
	}
	if called != 1 {
		t.Fatal("invalid arguments reached callback")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = tool.Execute(ctx, json.RawMessage(`{}`))
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestConstructionErrors(t *testing.T) {
	_, err := New("bad name", "desc", func(context.Context, emptyInput) (searchOutput, error) { return searchOutput{}, nil })
	if !errors.Is(err, ErrInvalidDefinition) {
		t.Fatal(err)
	}
	_, err = New("valid", "desc", func(context.Context, scalarParams) (searchOutput, error) { return searchOutput{}, nil })
	if !errors.Is(err, ErrUnsupportedInput) {
		t.Fatal(err)
	}
	type recursive struct {
		BaseParams `json:"-"`
		Next       *recursive `json:"next,omitempty"`
	}
	_, err = New("valid", "desc", func(context.Context, recursive) (searchOutput, error) { return searchOutput{}, nil })
	if !errors.Is(err, ErrUnsupportedInput) {
		t.Fatal(err)
	}
	type unsupported struct {
		BaseParams `json:"-"`
		Ch         chan int `json:"ch"`
	}
	_, err = New("valid", "desc", func(context.Context, unsupported) (searchOutput, error) { return searchOutput{}, nil })
	if !errors.Is(err, ErrUnsupportedInput) {
		t.Fatal(err)
	}
}

func TestExecutionAndOutputErrors(t *testing.T) {
	cause := errors.New("failed")
	tool, err := New("fail", "desc", func(context.Context, emptyInput) (searchOutput, error) { return searchOutput{}, cause })
	if err != nil {
		t.Fatal(err)
	}
	_, err = tool.Execute(context.Background(), json.RawMessage(`{}`))
	if !errors.Is(err, ErrExecution) || !errors.Is(err, cause) {
		t.Fatal(err)
	}
	tool, err = New("output", "desc", func(context.Context, emptyInput) (floatOutput, error) { return floatOutput{Value: math.NaN()}, nil })
	if err != nil {
		t.Fatal(err)
	}
	_, err = tool.Execute(context.Background(), json.RawMessage(`{}`))
	if !errors.Is(err, ErrOutputEncoding) {
		t.Fatal(err)
	}
}

// emptyInput 表示不需要业务输入字段的工具参数。
type emptyInput struct {
	BaseParams `json:"-"`
}
type scalarParams string

// ToolParams 用于验证即使实现标记接口，普通底层类型仍被拒绝。
func (scalarParams) ToolParams() {}

type floatOutput struct {
	BaseParams `json:"-"`
	Value      float64 `json:"value"`
}

// TestOutputConstraint 验证构造时拒绝普通类型和指针输出。
func TestOutputConstraint(t *testing.T) {
	_, err := New("scalar", "测试", func(context.Context, emptyInput) (scalarParams, error) { return "", nil })
	if !errors.Is(err, ErrUnsupportedOutput) {
		t.Fatal(err)
	}
	_, err = New("pointer", "测试", func(context.Context, emptyInput) (*searchOutput, error) { return nil, nil })
	if !errors.Is(err, ErrUnsupportedOutput) {
		t.Fatal(err)
	}
}
