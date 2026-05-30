# 鉴权与 RBAC 实施核查报告

本文档对照 `design-auth-and-rbac.md` 做逐项核查，并说明 **go build 失败** 的原因与修复方式。

---

## 一、设计复核清单（第十三节）逐项核对

| 项 | 设计要点 | 实现情况 | 说明 |
|----|----------|----------|------|
| 1 | Login：Username / Email 二选一，Password 必填 | ✅ | `auth.proto` 含 username/email 可选、password 必填；AuthUsecase Login 校验二选一 |
| 2 | User Create：password + password_confirm，可选 role_ids；PasswordHash 存储 | ✅ | `user.proto` CreateUserRequest 含 password、password_confirm、role_ids；Create 用例 bcrypt 写 PasswordHash、可选 SetRolesForUser |
| 3 | User Update：可选 role_ids（覆盖）、可选本人改密 | ✅ | UpdateUserRequest 含 role_ids、old_password/new_password/new_password_confirm；Update 用例支持角色覆盖与本人改密 |
| 4 | User ResetPassword：仅 admin，user_uuid + new_password + new_password_confirm | ✅ | ResetPassword RPC + 用例；AuthMiddleware 将 ResetPassword 列为 admin-only |
| 5 | Auth 豁免、需 admin 的 FullMethod、User Update/Delete 本人校验 | ✅ | isExemptMethod 含 Login/Refresh/Logout/HealthCheck；isAdminOnlyMethod 含 User Create/ResetPassword、Role SetUserRoles 及角色本身 ListRoles/GetRole/CreateRole/UpdateRole/DeleteRole；User Update/Delete 在 usecase 内用 authctx 校验 normal 仅能改/删自己 |
| 6 | roles / user_roles 表与 UserRole 实体含 deleted_at | ✅ | 实体与 migration 均含 deleted_at |
| 7 | JWT Claims 为 roles []string；authctx 支持 Roles/HasRole | ✅ | JWT claims 含 roles；authctx 提供 WithUser、UserID、Roles、HasRole、MustUserID |
| 8 | 实施顺序（Auth 二选一、user.proto 扩展、ResetPassword、User 创建/修改/重置） | ✅ | 已按第十二节顺序实现 |

---

## 二、第十二节实施顺序逐项核对

1. **配置与依赖**：config 与 .env 已增加 JWT/Redis；go.mod 已增加 jwt、redis、golang.org/x/crypto。若已在本机执行 `go mod tidy`，go.sum 已含 `github.com/golang-jwt/jwt/v5`，构建可正常通过。
2. **用户与密码**：User 实体与 migration 增加 password_hash（NOT NULL）；UserRepository 支持新列。
3. **角色与 user_roles**：Role、UserRole 实体与 migrations、RoleRepository、UserRoleRepository、RoleUsecase 已实现；GetUserRoles 对 normal 仅开放本人（authctx 校验）。
4. **Infrastructure 鉴权**：Redis 客户端、TokenManager（JWT，claims 含 roles）、TokenStore（黑名单 + Refresh 白名单）已实现。
5. **Auth 用例**：Login/Refresh/Logout、LoginRequest 二选一、Login 时写 roles 入 Token 已实现。
6. **authctx**：已实现。
7. **Proto 与 gRPC**：auth.proto、role.proto、user.proto 扩展及 ResetPassword、各 handler、gateway 注册均已实现。
8. **鉴权与权限拦截器**：AuthMiddleware 已实现并注册；User Create/ResetPassword、Role SetUserRoles 及**角色本身** ListRoles/GetRole/CreateRole/UpdateRole/DeleteRole 为 admin-only；User Update/Delete 在 usecase 内做本人校验。
9. **User 创建/修改/重置**：Create（密码+确认、可选角色）、Update（可选角色覆盖、可选本人改密）、ResetPassword 已实现。
10. **User/Order 等业务**：User Update/Delete 已做 normal 仅能改/删自己；当前工程未注册 Order 服务，若未来添加 Order，需同样经 AuthMiddleware 并在此处注明。
11. **Container**：Redis、TokenManager、TokenStore、RoleUsecase、AuthUsecase、UserUsecase（含 UserRoleRepository）等依赖已注入。
12. **测试与联调**：设计 11.4 的单元/集成测试未在本轮实现，可后续补充。

---

## 三、角色本身的增删改查（已实现）

- **角色本身的 CRUD**：已按「仅 admin 可操作」实现：
  - **ListRoles**：列出全部角色 → **仅 admin**（拦截器 admin-only）。
  - **GetRole**：按 id 查单个角色 → **仅 admin**。
  - **CreateRole**：创建角色（code、name）→ **仅 admin**。
  - **UpdateRole**：更新角色（id + 可选 code/name）→ **仅 admin**。
  - **DeleteRole**：删除角色（软删）→ **仅 admin**。
- **普通用户与角色**：GetMyRoles、GetUserRoles（normal 仅能查自己的角色）、SetUserRoles 仍为 **仅 admin**；角色实体的增删改查仅 admin，与设计一致。
- **角色初始数据**：设计未强制要求；若需登录即带角色，需在库中存在角色数据（如 admin/normal），可通过 migration 或运维/脚本初始化。

---

## 四、go build 失败原因与修复（本次修改引起 vs 环境）

### 4.1 你看到的错误

- **“missing go.sum entry for module providing package github.com/golang-jwt/jwt/v5”**  
  原因：本次在 **go.mod 中新增了直接依赖** `github.com/golang-jwt/jwt/v5`，但未在能成功拉取依赖的环境中执行 `go mod tidy` 或 `go get`，因此 **go.sum 里没有该模块的条目**。  
  结论：**由本次鉴权改造引入**（新增依赖未同步 go.sum）。

- **“tls: failed to verify certificate: x509: OSStatus -26276”**  
  原因：在通过 goproxy（如 goproxy.cn）或 sum 数据库（如 sum.golang.google.cn）拉取/校验依赖时出现的 **TLS 证书校验失败**，多与本地代理、证书链或 Go 环境配置有关。  
  结论：**不是本次代码改动导致**，属于环境/网络/代理问题。你之前能正常启动，多半是当时未新增依赖、未触发重新下载，或当时未使用会报错的代理/ sum 库。

### 4.2 修复方式（推荐在你本机执行）

在你**之前能正常构建/运行**的环境下执行其一即可：

```bash
cd /path/to/gogenesis
go mod tidy
```

或只补全 jwt 条目：

```bash
go get github.com/golang-jwt/jwt/v5@v5.2.1
```

执行成功后，go.sum 会写入 `github.com/golang-jwt/jwt/v5` 的校验和，`go build` 即可通过（在无 TLS 问题的环境下）。若本机也使用 goproxy.cn / sum.golang.google.cn 且出现同样 TLS 错误，可临时尝试：

- `GOPROXY=direct GOSUMDB=off go mod tidy`（仅用于补全 go.sum，完成后建议改回正常 GOPROXY/GOSUMDB）
- 或更换/关闭代理、排查本机证书后再执行 `go mod tidy`。

### 4.3 小结

- **go build 失败**：直接原因是 **本次修改新增了 jwt 依赖，go.sum 未更新**；在能正常拉依赖的环境执行一次 `go mod tidy` 即可修复。
- **TLS 报错**：与本次代码修改无关，需在出现该问题的环境中排查代理与证书。

---

## 五、结论

- 设计文档第十三节复核清单及第十二节实施顺序中的**鉴权与 RBAC 相关项均已实现**；**角色本身的增删改查**（ListRoles/GetRole/CreateRole/UpdateRole/DeleteRole）已实现且**仅 admin 可操作**，普通用户不能对角色进行增删改查。
- **go build**：若你已在本机执行 `go mod tidy`，go.sum 已补全，构建应可通过。若仍有「missing go.sum entry」或 TLS 报错，见第四节。

---

## 六、全局核查摘要（逻辑与遗漏）

- **Auth**：Login 严格 username/email 二选一 + password 必填；Refresh/Logout 与黑名单、Refresh 白名单一致；豁免方法仅 Login/Refresh/Logout/HealthCheck。
- **User**：Create 仅 admin，password+确认+可选 role_ids；Update/Delete 在 usecase 内校验 normal 仅能改/删自己；ResetPassword 仅 admin；gRPC handler 错误映射 PermissionDenied、NotFound、InvalidArgument、AlreadyExists 已做。
- **Role**：ListRoles/GetRole/CreateRole/UpdateRole/DeleteRole 仅 admin；GetMyRoles 任意登录用户；GetUserRoles 中 normal 仅能查自己（authctx 校验）；SetUserRoles 仅 admin。角色 CRUD handler 对 NotFound 返回 codes.NotFound。
- **依赖与配置**：Container 注入完整；config 含 JWT/Redis；migrations 含 password_hash、roles、user_roles。
- **未实现**：设计 11.4 的单元/集成测试；角色 code 重复时返回 AlreadyExists 需 DB 启用 TranslateError 或自行判断驱动错误（当前 CreateRole 失败统一返回 Internal）。
