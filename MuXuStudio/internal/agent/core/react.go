package core

import (
	"context"
	"fmt"
	"iter"

	"jieyuc.cn/muxu/studio/internal/agent/core/model"
	"jieyuc.cn/muxu/studio/internal/agent/core/schema"
	"jieyuc.cn/muxu/studio/internal/agent/core/tools"
)

type Agent struct {
	Name         string      `json:"name"`
	Instructions string      `json:"instructions"`
	Model        model.Model `json:"model"`
	Tools        tools.Tool  `json:"tools"`
}

type Runner interface {
	Run(context.Context, []*schema.Message) (*schema.Message, error)
}

// test 演示函数迭代器的消费方式，遇到指定值时停止。
func test(yield func(func(int) bool)) {
	for i := range yield {
		fmt.Println(i)
		if i == 4 {
			break
		}
	}
}

// shengchan 返回按需生成整数的迭代器，消费者停止后立即退出。
func shengchan() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range 10 {
			if !yield(i) {
				return
			}
		}
	}
}
