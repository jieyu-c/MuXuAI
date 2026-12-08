# Agent 运行与短期记忆

`react.Config` 保存模型、工具、指令及可选的 `Memory` 组件；`core.Runtime` 保存单次运行配置。运行时配置由框架只读使用，不应在运行期间被调用方修改。

```go
agent := react.NewReactAgent(&react.Config{
    Name: "assistant",
    Model: modelClient,
    Memory: memoryStore,
})

// 不传作用域：开发者提供并维护全部历史，框架不读取或写入记忆。
reply, err := agent.Run(ctx, messages, nil)

// 传入作用域：messages 只包含本轮新增消息，框架恢复历史并提交本轮轨迹。
reply, err = agent.Run(ctx, messages, &core.Runtime{
    Scope: &memory.Scope{
        OwnerID: ownerID,
        AgentID: "assistant-v1",
        SessionID: sessionID,
    },
})
```

`Runtime` 为 nil 或 `Scope` 为 nil 均表示关闭框架记忆。非空作用域必须完整提供三个标识，并配置 `Memory`；否则返回错误。`OwnerID` 应来自可信身份，调用方负责会话授权。框架不会自动识别或去重传入的历史。

## 记忆协议

`memory.ShortTermMemory` 通过 `Load`、`Commit` 和 `Clear` 管理会话。仓库提供协议及 ReAct 接入，具体存储由调用方注入，未内置 Redis 或数据库实现。

一次成功轮次包含新增输入、assistant 工具调用、tool 结果和最终回复；不包含恢复的历史及框架注入的 `Instructions`。因此指令更新会在下一次运行生效。模型或工具执行流程中断、取消时，不提交不完整轮次。工具返回的错误观察属于正常轨迹，若最终完成则一同保存。

提交携带快照版本及框架生成的轮次 ID。实现必须原子追加并进行版本检查；相同轮次 ID、相同内容重复提交应幂等成功，且优先于版本检查，相同 ID 不同内容或版本失效返回 `memory.ErrConflict`。清空或过期后，旧快照仍必须失效，不能通过重置版本重新接受旧写入。读写内容应深拷贝，实现应支持并发调用。

记忆读取失败会终止运行。提交失败时，`Run` 同时返回已生成的最终回复和包装后的错误；调用方应先处理错误，并自行决定是否展示回复。框架不会自动重跑模型、工具或提交。同一会话建议由调用方串行执行，版本检查无法撤销已发生的工具副作用。自动生成的轮次 ID 仅标识本次执行，重新调用 `Run` 不具备执行幂等性。

当前恢复全部已保存轮次，不自动裁剪或生成摘要；存储保留策略及未来的模型上下文窗口策略需按需扩展，并保持工具调用与结果完整配对。

## 分层约定

Agent 的运行时协议可使用 `schema.Message`。若接入项目的持久化层，应在 Agent 侧增加适配器，转换为 `biz` 拥有的纯领域模型；由 `biz` 声明仓储接口，`data` 实现并持有存储形态，最终由 `cmd` 通过 Wire 组装。不要在 core 中直接引入存储客户端，也不要让 data 接收 proto DTO。
