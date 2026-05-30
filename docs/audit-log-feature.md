# 审计日志功能说明

## 一、功能概述

- **记录**：对所有 gRPC 接口调用自动写入审计日志（操作人、功能、操作时间、请求/响应状态、IP、User-Agent、耗时等）。
- **查询**：分页查询，支持按**操作人 UUID**、**操作人用户名模糊**、**操作时间**、**操作功能**过滤；返回结果中 **operator_name** 通过关联 users 表在查询时补齐。
- **导出**：在查询条件基础上导出日志，单次上限 **50,000 条**（避免超时或卡死，符合常见实践）。
- **权限**：
  - **admin / audit 角色**：可查询和导出**全系统**所有用户的操作日志。
  - **普通用户（normal）**：仅可**查询**自己的操作日志，**无导出权限**。

## 二、数据表与字段（audit_logs）

| 字段 | 说明 |
|------|------|
| id | 主键 |
| operator_uuid | 操作人 UUID（未登录请求为空） |
| operator_name | 操作人名称（冗余，便于展示） |
| operator_source | 来源，如 jwt |
| action | gRPC FullMethod，如 /user.UserService/Create |
| resource_type | 资源类型（可扩展） |
| resource_id | 资源 ID（可扩展） |
| http_method | HTTP 方法 |
| request_path | 请求路径 |
| request_body_snapshot | 请求体摘要（可脱敏） |
| response_status | 响应状态，如 OK、INVALID_ARGUMENT |
| response_code | gRPC 状态码数值 |
| error_message | 错误信息 |
| ip_address | 客户端 IP |
| user_agent | User-Agent |
| duration_ms | 耗时（毫秒） |
| created_at | 操作时间 |

## 三、API

- **查询**：`GET /api/v1/audit-logs`，参数：page, page_size, operator_uuid, **operator_username**（用户名模糊）, action, time_from, time_to（Unix 秒）。
- **导出**：`POST /api/v1/audit-logs/export`，body 同查询条件 + limit（服务端最大 50,000）。

## 四、角色与权限矩阵

| 角色 | 查询范围 | 导出 |
|------|----------|------|
| admin | 全系统 | ✅ |
| audit | 全系统 | ✅ |
| normal | 仅本人 | ❌ |

## 五、实现要点

- **写入**：`AuditInterceptor` 在 Auth 之后、业务 handler 之后统一写入一条记录。
- **查询**：ListAuditLogs 根据当前用户角色决定是否强制 operator_uuid=当前用户（normal 仅本人）；支持 operator_username 模糊过滤；返回每条日志的 operator_name 由 repository 层 LEFT JOIN users 在查询时填充，无需异步任务回写。
- **导出**：ExportAuditLogs 同上（条件含 operator_username），中间件与 handler 校验 admin 或 audit；单次 limit 上限 50,000。
- **角色**：migration `20260209110001_seed_roles` 会插入 admin、normal、audit 三个角色（若表为空）。

## 六、导出条数上限

- 常量：`auditlog.ExportMaxLimit = 50000`。
- 若需调整，修改 `internal/application/auditlog/model.go` 中的 `ExportMaxLimit` 即可。
