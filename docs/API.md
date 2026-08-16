# API 文档

所有接口均返回 JSON，错误时返回 HTTP 4xx/5xx 状态码及错误信息。

## 探头相关

### POST /probes

登记新探头。

请求体：
```json
{
  "id": "probe-1",
  "model": "A123"
}
```

成功返回 201 和探头对象。

### GET /probes?model=xxx

按型号查询可用探头（最近一次校准合格且在有效期内，且未被占用）。

响应体：探头数组。

## 校准记录相关

### POST /calibrations

登记校准记录。

请求体：
```json
{
  "id": "cal-1",
  "probe_id": "probe-1",
  "qualified": true,
  "valid_until": "2025-12-31T00:00:00Z"
}
```

注：`valid_until` 为 RFC3339 格式时间字符串。

## 检测任务相关

### POST /tasks

登记检测任务。

请求体：
```json
{
  "id": "task-1",
  "probe_model": "A123"
}
```

### POST /tasks/{id}/assign

为任务分配探头。系统会从该任务指定型号的可用探头中选择一个，并将探头标记为占用。

成功返回 200 和更新后的任务对象（包含 `assigned_probe_id`）。

### POST /tasks/{id}/complete

完成任务并释放探头。任务必须已分配探头且未完成。

成功返回 200 和更新后的任务对象。
