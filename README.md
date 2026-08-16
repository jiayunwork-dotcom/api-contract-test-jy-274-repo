# api-contract-test

批量 API 回归 / 契约测试 CLI（纯 Go 标准库，离线可用）。

对接口响应做两类检查：

- `check`：用一份契约（JSON）校验响应体是否满足「状态码 + 必需字段 + 字段类型」。
- `diff`：对比两个响应体（基线 vs 当前），列出新增 / 删除 / 变更的字段。

## 用法

```bash
# 契约校验
api-contract-test check --spec example/spec.json --response example/response.json --status 200

# 响应差异比对
api-contract-test diff --base example/base.json --cur example/cur.json

# 指定输出格式
api-contract-test check --spec example/spec.json --response example/response.json --format json
```

## 契约文件格式（example/spec.json）

```json
{
  "endpoint": "/api/user",
  "method": "GET",
  "status": 200,
  "fields": [
    {"name": "id", "type": "number", "required": true},
    {"name": "name", "type": "string", "required": true}
  ]
}
```

可用类型：`string` `number` `bool` `object` `array` `any`。
