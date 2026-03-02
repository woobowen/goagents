# goagents API 文档

默认服务地址：`http://localhost:8080`

> 除 `GET /healthz` 外，其余接口都使用 **SSE**（`text/event-stream`）返回过程与结果。
> 建议 `curl` 增加 `-N` 参数以实时查看流式事件。

## 通用说明

### 统一用户画像字段（Profile）
以下字段用于 `POST /studyplan`、`POST /pretest`、`POST /knowledge-quiz`、`POST /knowledge-explanation`：

- `age`：`number`，可选，年龄，不能为负数。
- `gender`：`string`，可选。
- `language`：`string`，可选，传入时不能为空串。
- `duration`：`string`，可选，传入时不能为空串。
- `profile_text`：`string`，可选，自定义补充画像文本。

### SSE 事件格式
所有流式接口返回事件形如：

```text
event: running|finished|failed|result|error
data: {"task_id":"...","message":"...","data":...}
```

- `running` / `finished` / `failed` 通常带 `task_id`。
- `result` 携带最终结果数据在 `data` 字段。
- `error` 常见于请求校验失败。

---

## 1) 健康检查

### `GET /healthz`

- 用途：探活。
- 返回：`200 OK`，响应体 `ok`。

### curl 示例

```bash
curl -i http://localhost:8080/healthz
```

---

## 2) 学习计划生成

### `POST /studyplan`

- 用途：根据用户画像生成学习计划。
- 请求体：仅 Profile 字段。
- 返回：SSE。
  - 阶段1：画像分析（running/finished）
  - 阶段2：学习计划生成（running/finished）
  - 最终：`event: result`

### 请求体示例

```json
{
  "age": 20,
  "gender": "男",
  "language": "Go",
  "duration": "7天",
  "profile_text": "有一点 Python 基础，第一次系统学 Go"
}
```

### curl 示例

```bash
curl -N -X POST http://localhost:8080/studyplan \
  -H "Content-Type: application/json" \
  -d @- <<"JSON"
{
  "age": 20,
  "gender": "男",
  "language": "Go",
  "duration": "7天",
  "profile_text": "有一点 Python 基础，第一次系统学 Go"
}
JSON
```

### result 中 `data` 示例

```json
{
  "stages": [
    {
      "stage_name": "第1天",
      "knowledge_points": ["Go 环境与基础语法", "变量与类型"]
    },
    {
      "stage_name": "第2天",
      "knowledge_points": ["流程控制", "函数"]
    }
  ]
}
```

---

## 3) 学前测生成

### `POST /pretest`

- 用途：根据用户画像生成选择题学前测。
- 请求体：Profile 字段 + `question_count`（可选）。
- `question_count` 规则：
  - 不传时使用配置 `pretest.default_count`（默认 20）
  - 超过 `pretest.max_count`（默认 50）会被截断
  - 必须是正整数
- 返回：SSE。
  - 阶段1：画像分析
  - 阶段2：学前测生成
  - 最终：`event: result`

### 请求体示例

```json
{
  "age": 20,
  "gender": "女",
  "language": "Go",
  "duration": "10天",
  "profile_text": "写过 Java，没写过 Go",
  "question_count": 5
}
```

### curl 示例

```bash
curl -N -X POST http://localhost:8080/pretest \
  -H "Content-Type: application/json" \
  -d @- <<"JSON"
{
  "age": 20,
  "gender": "女",
  "language": "Go",
  "duration": "10天",
  "profile_text": "写过 Java，没写过 Go",
  "question_count": 5
}
JSON
```

### result 中 `data` 示例

```json
{
  "questions": [
    {
      "stem": "以下哪个关键字用于声明变量？",
      "options": ["A. let", "B. var", "C. define", "D. const"],
      "answer": "B。Go 中使用 var 声明变量，const 声明常量。"
    }
  ]
}
```

---

## 4) 知识点小测试

### `POST /knowledge-quiz`

- 用途：根据用户画像和指定知识点生成小测试（选择题）。
- 请求体：Profile 字段 + `knowledge_point`（必填，非空）+ `question_count`（可选）。
- `question_count` 规则：
  - 不传时使用配置 `pretest.default_count`（默认 20）
  - 超过 `pretest.max_count`（默认 50）会被截断
  - 必须是正整数
- 返回：SSE。
  - 阶段1：画像分析
  - 阶段2：知识点小测试生成
  - 最终：`event: result`

### 请求体示例

```json
{
  "knowledge_point": "二分查找",
  "age": 18,
  "gender": "男",
  "language": "Go",
  "duration": "3天",
  "profile_text": "会数组和循环，不熟悉时间复杂度",
  "question_count": 5
}
```

### curl 示例

```bash
curl -N -X POST http://localhost:8080/knowledge-quiz \
  -H "Content-Type: application/json" \
  -d @- <<"JSON"
{
  "knowledge_point": "二分查找",
  "age": 18,
  "gender": "男",
  "language": "Go",
  "duration": "3天",
  "profile_text": "会数组和循环，不熟悉时间复杂度",
  "question_count": 5
}
JSON
```

### result 中 `data` 示例

```json
{
  "knowledge_point": "二分查找",
  "questions": [
    {
      "stem": "在有序升序数组中查找目标值，二分查找每次如何缩小区间？",
      "options": ["A. 丢弃一半元素", "B. 丢弃一个元素", "C. 不缩小区间", "D. 随机丢弃"],
      "answer": "A。通过中点比较后保留一半可能区间。"
    }
  ]
}
```

---

## 5) 知识点讲解

### `POST /knowledge-explanation`

- 用途：给定知识点和用户画像，分三步生成：
  1. 用户画像分析
  2. Markdown 讲解内容
  3. 讲解内容对应的结构化思维导图
- 请求体：Profile 字段 + `knowledge_point`（必填，非空）。
- 返回：SSE。
  - 阶段1：画像分析（running/finished）
  - 阶段2：知识点讲解生成（running/finished）
  - 阶段3：思维导图生成（running/finished）
  - 最终：`event: result`

### 请求体示例

```json
{
  "knowledge_point": "二分查找",
  "age": 18,
  "gender": "男",
  "language": "Go",
  "duration": "3天",
  "profile_text": "会数组和循环，不熟悉时间复杂度"
}
```

### curl 示例

```bash
curl -N -X POST http://localhost:8080/knowledge-explanation \
  -H "Content-Type: application/json" \
  -d @- <<"JSON"
{
  "knowledge_point": "二分查找",
  "age": 18,
  "gender": "男",
  "language": "Go",
  "duration": "3天",
  "profile_text": "会数组和循环，不熟悉时间复杂度"
}
JSON
```

### result 中 `data` 示例

```json
{
  "knowledge_point": "二分查找",
  "markdown": "# 二分查找\n\n## 直觉理解\n...",
  "mind_map": {
    "root_topic": "二分查找",
    "main_branches": [
      {
        "title": "核心思想",
        "summary": "每次比较中点并将区间缩小一半",
        "sub_topics": ["有序前提", "左右边界", "循环终止"]
      }
    ]
  }
}
```

---

## 常见错误

- 非法 JSON：返回 `event: error`
- 多个 JSON 值：返回 `event: error`
- `age < 0`：返回 `event: error`
- `language` 或 `duration` 传空串：返回 `event: error`
- `question_count <= 0`：`/pretest`、`/knowledge-quiz` 返回 `event: error`
- `knowledge_point` 为空：`/knowledge-quiz`、`/knowledge-explanation` 返回 `event: error`
- 上游 LLM 异常：返回 `event: failed`
