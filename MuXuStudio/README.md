# Kratos 项目模板

本项目是用于创建 Kratos 服务的模板，提供 HTTP 和 gRPC 传输、以 Protobuf 为先的 API、Wire 依赖注入、OpenAPI 文档生成，以及一个简单的 CRUD 示例。

可以基于本仓库创建新服务。内置示例资源仅用于展示 API 设计、分层、代码生成和测试方式；创建实际项目时，请替换为自己的领域模型。

## 创建新项目

1. 复制本模板，或基于模板生成仓库。
2. 更新 Go 模块路径：

```bash
go mod edit -module github.com/your-org/your-service
```

3. 替换引用模板模块的现有导入路径。
4. 根据服务名称调整命令、服务元数据和示例 API 包名。
5. 将示例 CRUD 资源替换为自己的资源。
6. 重新生成代码并验证项目：

```bash
make all
go test ./...
```

## 内置功能

- Kratos HTTP 和 gRPC 服务配置。
- Protobuf API 定义及生成的 Go 代码。
- OpenAPI 文档生成。
- 基于 Wire 的依赖注入。
- 分层的 `service`、`biz` 和 `data` 包。
- 示例资源使用的轻量级内存仓储。
- 服务层单元测试。
- 服务端流式和双向流式通信示例。

## 项目结构

```text
api/                  Protobuf API 及生成的绑定代码
cmd/                  应用入口
configs/              本地配置
internal/server/      HTTP 和 gRPC 服务器构建
internal/service/     面向传输层的服务方法
internal/biz/         用例、实体、错误及仓储接口
internal/data/        仓储实现
buf.yaml              Buf 模块及第三方 Protobuf 依赖声明
buf.lock              第三方 Protobuf 依赖版本锁定
openapi.yaml          生成的 OpenAPI 文档
```

## API 模板实践

示例 CRUD API 展示了 Kratos 项目中的常见约定：

- 面向资源的方法：创建、获取、列表查询、更新和删除。
- 使用 `google.api.http` 声明 HTTP 注解。
- 使用 `google.api.field_behavior` 标记必填字段。
- 列表请求包含 `page_size`、`page_token`、`filter` 和 `order_by`。
- 使用 `go.einride.tech/aip/pagination` 实现分页。
- 使用 `google.protobuf.FieldMask` 和 `fieldmask.Update` 实现局部更新。
- 定义服务端单向流式和双向流式 RPC。

内存数据层有意保持简单，用于展示各层之间的数据流转，并未实现完整的查询引擎。实际仓储可以在 SQL、Ent 或其他存储层中应用解析后的过滤和排序条件。

## 开发命令

### VS Code 的 Protobuf 支持

从仓库根目录打开 `MuXuStudio.code-workspace`，或直接打开 `MuXuStudio/` 文件夹，并启用推荐的 **Buf** 插件（`bufbuild.vscode-buf`）。工作区已配置 `.proto` 语言关联和默认格式化器。若同时安装了其他 Protobuf 语言插件，建议在此工作区禁用它们，避免重复诊断。

`buf.yaml` 已声明 `buf.build/googleapis/googleapis` 依赖，`buf.lock` 锁定其版本。Buf 语言服务器使用这些配置解析 `google/api/annotations.proto`、`google/api/field_behavior.proto` 等导入，不需要手动下载到 `third_party/` 或配置 `protoc -I`。`google/protobuf/*.proto` 属于 Buf 内置的标准类型。

在 `MuXuStudio/` 目录验证导入：

```bash
buf build
```

新增或更新第三方依赖时，修改 `buf.yaml` 的 `deps`，然后执行并提交更新后的 `buf.lock`：

```bash
buf dep update
buf build
```

若编辑器仍显示旧的导入错误，执行命令面板中的 `Buf: Start Buf Language Server` 重启语言服务器。插件默认从 PATH 查找 Buf；需要指定其他安装位置时，可在个人 VS Code 设置中配置 `buf.commandLine.path`。

安装代码生成工具：

```bash
make init
```

重新生成 API 绑定代码和 OpenAPI 文档：

```bash
make api
```

重新生成配置的 Protobuf 代码：

```bash
make config
```

执行全部代码生成步骤、Wire 依赖注入生成和模块整理：

```bash
make all
```

构建：

```bash
make build
```

测试：

```bash
go test ./...
```

## 本地运行

```bash
go run ./cmd/server -conf ./configs
```

默认本地监听地址在 `configs/config.yaml` 中配置：

- HTTP：`0.0.0.0:8000`
- gRPC：`0.0.0.0:9000`

## Docker 部署

```bash
docker build -t <your-image-name> .
docker run --rm -p 8000:8000 -p 9000:9000 \
  -v </path/to/your/configs>:/data/conf \
  <your-image-name>
```

## HTTP 令牌认证

HTTP 路由使用共享的 AES-256-GCM 令牌管理器。将 `server.token.key` 配置为使用标准 Base64 编码的 32 字节随机密钥，并将 `server.token.ttl` 配置为有效时长（默认配置为 `7200s`）。配置从 `TOKEN_KEY` 读取密钥；配置缺失或无效时，服务将停止启动。

启动服务前生成并导出密钥：

```bash
export TOKEN_KEY="$(openssl rand -base64 32)"
```

多个实例之间及服务重启前后应使用相同密钥，以保持令牌有效。请将密钥存放在密钥管理服务或部署环境中，切勿提交到源码仓库。

访问受保护的接口时，发送 `Authorization: Bearer <token>`。允许公开访问的方法与路径组合在 `internal/server/public.go` 中列出；目前注册接口和预留的登录路径允许公开访问，登录 RPC 尚未实现。`GET /api/v1/ping` 当前需要认证。令牌缺失、格式错误、过期或被篡改时，返回 HTTP 401。处理函数通过 `identity.UserID(ctx)` 获取已验证的整数用户 ID。
