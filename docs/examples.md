# 使用示例

以下示例演示完整流程：登记探头、校准、登记任务、分配、完成、查询。

```bash
# 登记探头
curl -X POST http://localhost:8080/probes -H "Content-Type: application/json" -d '{"id":"p1","model":"M1"}'

# 登记校准
curl -X POST http://localhost:8080/calibrations -H "Content-Type: application/json" -d '{"id":"c1","probe_id":"p1","qualified":true,"valid_until":"2025-12-31T00:00:00Z"}'

# 登记任务
curl -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"id":"t1","probe_model":"M1"}'

# 分配探头
curl -X POST http://localhost:8080/tasks/t1/assign

# 完成任务
curl -X POST http://localhost:8080/tasks/t1/complete

# 查询可用探头
curl "http://localhost:8080/probes?model=M1"
```
