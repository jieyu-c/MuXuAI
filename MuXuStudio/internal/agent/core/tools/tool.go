package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"

	reflector "github.com/invopop/jsonschema"
	validator "github.com/santhosh-tekuri/jsonschema/v6"
)

var namePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

type typedTool[In Params, Out Params] struct {
	definition  Definition
	inputSchema *validator.Schema
	execute     ExecuteFunc[In, Out]
}

// New 在构造时反射并编译输入 Schema，In、Out 必须是实现 Params 的具名结构体，Out 必须可序列化为 JSON。
// 同一工具被并发执行时，执行函数也必须支持并发调用。
func New[In Params, Out Params](name, description string, execute ExecuteFunc[In, Out]) (Tool, error) {
	if !namePattern.MatchString(name) || strings.TrimSpace(description) == "" || execute == nil {
		return nil, ErrInvalidDefinition
	}
	typ := reflect.TypeFor[In]()
	if typ.Kind() != reflect.Struct || typ.Name() == "" {
		return nil, ErrUnsupportedInput
	}
	// 接口标记不能限制底层类型，构造时仍需排除指针、接口及具名普通类型。
	outputType := reflect.TypeFor[Out]()
	if outputType.Kind() != reflect.Struct || outputType.Name() == "" {
		return nil, ErrUnsupportedOutput
	}
	if err := checkType(typ, map[reflect.Type]bool{}); err != nil {
		return nil, err
	}
	r := reflector.Reflector{
		DoNotReference: true,
		Anonymous:      true,
	}
	generated := r.ReflectFromType(typ)
	describe(generated, typ)
	data, err := json.Marshal(generated)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSchema, err)
	}
	doc, err := validator.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSchema, err)
	}
	compiler := validator.NewCompiler()
	const location = "https://muxu.invalid/tool-input.json"
	if err = compiler.AddResource(location, doc); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSchema, err)
	}
	compiled, err := compiler.Compile(location)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSchema, err)
	}
	return &typedTool[In, Out]{definition: Definition{Name: name, Description: description, Parameters: data}, inputSchema: compiled, execute: execute}, nil
}

// Definition 返回工具定义副本，避免外部修改缓存的 Schema。
func (t *typedTool[In, Out]) Definition() Definition {
	def := t.definition
	def.Parameters = append(json.RawMessage(nil), def.Parameters...)
	return def
}

// Execute 校验并解码输入、调用强类型执行函数，再将自定义输出编码为 JSON。
func (t *typedTool[In, Out]) Execute(ctx context.Context, arguments json.RawMessage) (json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// 保留数字精度用于 Schema 校验，同时拒绝首个 JSON 值之后的多余内容。
	value, err := validator.UnmarshalJSON(bytes.NewReader(arguments))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidArguments, err)
	}
	if err = t.inputSchema.Validate(value); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidArguments, err)
	}
	var input In
	if err = json.Unmarshal(arguments, &input); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidArguments, err)
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	output, err := t.execute(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrExecution, err)
	}
	data, err := json.Marshal(output)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrOutputEncoding, err)
	}
	return data, nil
}

// checkType 仅允许默认 JSON 表示可预测的输入类型。
// 拒绝自定义编解码、递归类型和嵌入字段，避免 Schema 与实际解码不一致；可选字段使用 omitempty。
func checkType(t reflect.Type, visiting map[reflect.Type]bool) error {
	if visiting[t] {
		return fmt.Errorf("%w: recursive type %s", ErrUnsupportedInput, t)
	}
	visiting[t] = true
	defer delete(visiting, t)
	unmarshaler := reflect.TypeFor[json.Unmarshaler]()
	marshaler := reflect.TypeFor[json.Marshaler]()
	if t.Implements(unmarshaler) || t.Implements(marshaler) || (t.Kind() != reflect.Pointer && (reflect.PointerTo(t).Implements(unmarshaler) || reflect.PointerTo(t).Implements(marshaler))) {
		return fmt.Errorf("%w: custom JSON codec on %s", ErrUnsupportedInput, t)
	}
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array:
		return checkType(t.Elem(), visiting)
	case reflect.Struct:
		names := map[string]bool{}
		for f := range t.Fields() {
			if !f.IsExported() || f.Tag.Get("json") == "-" {
				continue
			}
			if f.Anonymous {
				return fmt.Errorf("%w: embedded field %s", ErrUnsupportedInput, f.Name)
			}
			parts := strings.Split(f.Tag.Get("json"), ",")
			name := parts[0]
			if name == "" {
				name = f.Name
			}
			if names[name] {
				return fmt.Errorf("%w: duplicate field %s", ErrUnsupportedInput, name)
			}
			names[name] = true
			if slices.Contains(parts[1:], "string") {
				return fmt.Errorf("%w: json string option", ErrUnsupportedInput)
			}
			if err := checkType(f.Type, visiting); err != nil {
				return err
			}
		}
		return nil
	case reflect.Bool, reflect.String, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrUnsupportedInput, t)
	}
}

// describe 递归将结构体的 description 标签写入对应字段的 Schema。
func describe(s *reflector.Schema, t reflect.Type) {
	if s == nil {
		return
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			name := strings.Split(f.Tag.Get("json"), ",")[0]
			if name == "-" {
				continue
			}
			if name == "" {
				name = f.Name
			}
			property, ok := s.Properties.Get(name)
			if !ok {
				continue
			}
			if text := f.Tag.Get("description"); text != "" {
				property.Description = text
			}
			describe(property, f.Type)
		}
	case reflect.Slice, reflect.Array:
		describe(s.Items, t.Elem())
	}
}
