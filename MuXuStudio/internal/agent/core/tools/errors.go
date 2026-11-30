package tools

import "errors"

var (
	ErrInvalidDefinition = errors.New("tools: invalid definition")
	ErrUnsupportedInput  = errors.New("tools: unsupported input type")
	ErrUnsupportedOutput = errors.New("tools: unsupported output type")
	ErrSchema            = errors.New("tools: cannot build schema")
	ErrInvalidArguments  = errors.New("tools: invalid arguments")
	ErrExecution         = errors.New("tools: execution failed")
	ErrOutputEncoding    = errors.New("tools: cannot encode output")
)
