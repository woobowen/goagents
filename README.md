# goagents

一个基于 Go 的 LLM 应用服务，提供与学习场景相关的多类生成能力（SSE 流式返回）：
- 学习计划生成（study plan）
- 学前测生成（pretest）
- 知识点小测试（knowledge quiz）
- 知识点讲解 + 结构化思维导图（knowledge explanation + mind map）

## 功能概览

- 统一用户画像输入（年龄、语言、学习时长、补充信息等）
- 多阶段任务编排（如：先画像分析，再生成结果）
- OpenAI-compatible Chat Completions 调用
- JSON Schema 结构化输出（含降级策略）
- SSE 事件流状态反馈（`running`/`finished`/`failed`/`result`）

## 项目结构

```text
.
├── cmd/goagents/main.go
├── internal/
│   ├── api/
│   ├── config/
│   ├── llm/
│   └── studyplan/
├── docs/api.md
├── config.yaml
└── Dockerfile
```

## 快速开始（本地）

### 1) 准备配置

默认读取 `./config.yaml`，也可通过 `CONFIG_PATH` 指定配置文件。

至少需要提供可用的 API Key：

```bash
export OPENAI_API_KEY="<your-api-key>"
```

如果你在 `config.yaml` 中配置了 `openai.api_key`，也可以不设置环境变量（不推荐把密钥写入仓库）。

### 2) 启动服务

```bash
go run ./cmd/goagents
```

默认监听 `:8080`。

### 3) 快速验证

```bash
curl -i http://localhost:8080/healthz
```

## API 文档

完整接口说明与 curl 示例见：
- `docs/api.md`

当前主要接口：
- `GET /healthz`
- `POST /studyplan`
- `POST /pretest`
- `POST /knowledge-quiz`
- `POST /knowledge-explanation`

## 开发命令

```bash
go build ./...
go test ./...
go test -v ./...
go vet ./...
```

如果本机环境对默认 Go 缓存目录有权限限制，可改用：

```bash
GOCACHE=/tmp/go-build go test ./...
```

## Docker

### 构建镜像

```bash
docker build -t goagents:latest .
```

### 运行容器

```bash
docker run --rm -p 8080:8080 \
  -e OPENAI_API_KEY="<your-api-key>" \
  goagents:latest
```

容器内默认使用：
- `CONFIG_PATH=/app/config.yaml`

## 配置说明（config.yaml）

- `server.port`: 服务端口
- `openai.api_key`: API Key（可被环境变量覆盖）
- `openai.model`: 模型名
- `openai.base_url`: OpenAI-compatible 网关地址
- `openai.temperature`: 采样温度
- `defaults.*`: 用户画像默认值
- `pretest.default_count` / `pretest.max_count`: 题目数量默认与上限

## 说明

- 本项目返回给客户端的错误信息为统一中文文案；服务端日志会记录具体失败阶段与底层错误。
- `knowledge-explanation` 流程为：画像分析 -> 讲解生成 -> 思维导图生成。
