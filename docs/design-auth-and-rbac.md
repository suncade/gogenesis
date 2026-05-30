# 鉴权与基于角色的访问控制（Auth & RBAC）设计方案

本文档在前期 JWT + Redis 鉴权方案基础上，按你的要求进行二次核查与完善，涵盖：用户实体扩展、Auth 用例、Proto 拆分策略、拦截器注册、中间件与上下文设计、角色表与权限矩阵、User/Order 等业务的鉴权与权限整改等。便于再次复核与确认方案完整性与逻辑一致性。

---

## 一、设计原则与目标

- **鉴权**：JWT（Access 1h + Refresh 7d）+ Redis 黑名单/白名单，支持登出与撤销。
- **授权**：基于角色的访问控制（RBAC），至少两种角色：`admin`、`normal`。
  - **admin**：对 user 表及未来其它业务数据（如 order）具备增删改查权限；可管理角色与用户-角色关系。
  - **normal**：系统普通用户。仅可**修改自己的** user 信息，不可修改 user 表中其它用户的信息；对其它业务数据（如 order 及未来业务）可正常增删改查。
- **工程规范**：遵循现有分层（config → infrastructure → application → interface），符合 Go 社区常见实践（单一职责、接口在 domain/application、实现 in infrastructure/interface）。

---

## 二、用户实体扩展与表结构（为 Migration 准备）

### 2.1 领域实体

**文件**：`internal/domain/entity/user.go`

- 在现有 `User` 上**新增字段**：
  - `PasswordHash string`：bcrypt 哈希，用于登录校验。
  - 不在实体中暴露明文密码；注册/修改密码时在 application 层哈希后写入。

**GORM 标签建议**：

```go
PasswordHash string `gorm:"column:password_hash;size:255;not null"`
```

- **说明**：本工程为新工程，users 表无存量数据，密码为必填项，故 `password_hash` 设计为 **NOT NULL**，不做可空兼容。

### 2.2 数据库表与 Migration

- **users 表**：新增一列 `password_hash`（VARCHAR(255)，**NOT NULL**）。
- **Migration 准备**：
  - 在工程中约定 migration 目录，例如：`internal/infrastructure/database/migrations` 或与现有工具（如 golang-migrate）对齐的 `migrations/`。
  - 新增一条 migration（如 `YYYYMMDDHHMMSS_add_password_hash_to_users.up.sql`）内容为：
    - `ALTER TABLE users ADD COLUMN password_hash VARCHAR(255) NOT NULL;`（若表为新建则可直接在建表语句中包含该列。）
  - 对应的 `.down.sql`：`ALTER TABLE users DROP COLUMN IF EXISTS password_hash;`

实施时根据项目实际采用的 migration 工具选定目录与命名规范；本方案约定「users 表增加 password_hash 字段且不可为空」。

---

## 三、Auth 用例（与 User 解耦）

### 3.1 包位置与职责

- **包路径**：`internal/application/auth`。
- **职责**：仅负责「登录 / 刷新 / 登出」及与 Token 相关的业务规则；不直接依赖 user 的「业务用例」（如 CreateUser、GetAll），仅依赖「按用户名/邮箱查用户、校验密码」所需能力。

### 3.2 依赖与接口

- **依赖**：
  - 用户查询与密码校验：通过 **repository.User**（如 `GetByUsernameOrEmail`）或通过 **user.UserUsecase** 的只读能力（如按标识查用户）均可；推荐为减少循环依赖，Auth 用例直接依赖 **repository.User**，并在 container 中注入同一 UserRepository。
  - **TokenManager**：生成/解析 Access、Refresh JWT（接口定义在 `internal/infrastructure/auth` 或 `internal/application/auth` 的 port 层，实现 in infrastructure）。
  - **TokenStore**：Redis 黑名单 + Refresh 白名单（接口同上，实现 in infrastructure）。

- **AuthUsecase 接口**（示例）：

```go
// internal/application/auth/usecase.go
type AuthUsecase interface {
    Login(ctx context.Context, req LoginRequest) (accessToken, refreshToken string, expiresIn int64, err error)
    RefreshToken(ctx context.Context, refreshToken string) (newAccess, newRefresh string, expiresIn int64, err error)
    Logout(ctx context.Context, accessToken, refreshToken string) error
}
```

- **LoginRequest**（明确约定）：
  - 拆成 **Username**、**Email** 两个**可选**字段，加 **Password**（必填）。
  - **业务层规则**：二者至少填其一、都支持。即支持「用用户名登录」或「用邮箱登录」；若同时传了 Username 与 Email，可由业务层约定优先顺序（如优先 Username），或校验只允许传一个。推荐校验「有且仅有一个非空」（二选一），避免歧义。
  - Proto 定义示例：`username`、`email` 均为 optional；`password` 为 required。Handler/UseCase 内校验：`(username != "" && email == "") || (username == "" && email != "")`，否则返回 InvalidArgument。

与现有 **user** 用例完全解耦：user 用例不依赖 auth，auth 仅依赖 user 的 repository（或只读接口），符合「按能力分包」的常见做法。

---

## 四、Proto 与 gRPC 设计：Auth 独立 vs 合入 User

### 4.1 结论：**独立 auth.proto 更合理**

- **推荐**：为鉴权单独定义 **`api/proto/auth/auth.proto`**，并对应 **AuthService** 与 **internal/interface/grpc/auth** 的 gRPC 处理器。
- **理由**：
  1. **单一职责**：user.proto 描述「用户资源」的 CRUD；auth 描述「登录/会话/登出」，变更频率与生命周期不同。
  2. **可复用性**：未来若有其它服务或网关仅需「鉴权 RPC」，可单独依赖 auth.proto，而不拖带 user 全量定义。
  3. **权限与路由清晰**：Auth 的 Login/Refresh/Logout 为「匿名可访问」；User 的 Create/Update/Delete 等为「需认证且部分需 admin」。分离后，拦截器按 service/method 做豁免列表更清晰（例如放行 `auth.AuthService/*`）。
  4. **与 Go 社区常见做法一致**：很多项目将 auth、user、order 等按「资源/能力」拆成不同 proto 包。

### 4.2 建议结构

- **api/proto/auth/auth.proto**：
  - `AuthService`：
    - `Login(LoginRequest) returns (LoginResponse)`
    - `RefreshToken(RefreshTokenRequest) returns (LoginResponse)`
    - `Logout(LogoutRequest) returns (google.protobuf.Empty)`
  - **LoginRequest**：`username`（optional）、`email`（optional）、`password`（required）。业务层二选一：有且仅有一个 of username/email 非空，否则返回 InvalidArgument。
  - HTTP 映射（grpc-gateway）：
    - `POST /api/v1/auth/login`
    - `POST /api/v1/auth/refresh`
    - `POST /api/v1/auth/logout`
- **internal/interface/grpc/auth**：
  - 新建 handler，实现 `auth.AuthServiceServer`，注入 `AuthUsecase`，内部调用 `AuthUsecase.Login/RefreshToken/Logout` 并映射为 proto 响应；Login 时校验 Username/Email 二选一。

这样 **user.proto** 保持现有用户 CRUD 不变（见第十节对 Create/Update/ResetPassword 的扩展）；**auth.proto** 仅负责认证相关 RPC，边界清晰、维护友好。

---

## 五、gRPC 拦截器注册（gateway/server.go）

### 5.1 设计说明

- 当前在 `startGRPCServer` 中通过 `grpc.NewServer(grpc.ChainUnaryInterceptor(...))` 注册拦截器；**鉴权应在业务逻辑之前、日志之后**（或与日志顺序视需求对调），以便：
  - 未认证请求也能被 Tracing/Logging 记录；
  - 认证失败时返回 `codes.Unauthenticated`，不进入业务 handler。

### 5.2 推荐注册顺序与代码示例

**顺序**：Tracing → Logging → **Auth**（推荐 Auth 最后，这样先打日志再鉴权）。

```go
// startGRPCServer 中
s := grpc.NewServer(
    grpc.ChainUnaryInterceptor(
        TracingMiddleware(),
        GRPCLoggingMiddleware(container),
        AuthMiddleware(container),  // 新增：认证与上下文注入
    ),
)
```

- **AuthMiddleware** 内部：
  - 若 method 属于豁免列表（如 `auth.AuthService/Login`、`auth.AuthService/RefreshToken`、`auth.AuthService/Logout`、`health_check.HealthCheckService/*`），直接 `handler(ctx, req)`。
  - 否则从 gRPC metadata 读取 `authorization`，解析 `Bearer <access_token>`，调用 TokenManager.ParseToken + TokenStore.IsTokenBlacklisted，通过则将 Claims（含 UserID、Roles）写入 context，再调用 handler；失败则返回 `status.Error(codes.Unauthenticated, "invalid or missing token")`。

该设计与描述一致；代码层面仅新增一行 `AuthMiddleware(container)` 即可。

### 5.3 业务侧鉴权与权限整改（User、Order 等）

引入 Auth Token 机制后，**所有需保护的 gRPC 服务**均应经过鉴权拦截器，并按要求做权限与业务逻辑调整，不遗漏。

- **统一规则**：
  - **仅豁免**：`auth.AuthService` 的 Login/Refresh/Logout、`health_check.HealthCheckService` 的全部方法（匿名可访问）。
  - **其余服务**：`user.UserService`、`order.OrderService`（及未来其它业务服务）、`role.RoleService` 等，**一律经过 AuthMiddleware**：未带有效 Access Token 的请求返回 401，不进入业务 handler。
- **User 服务**：
  - 所有方法（GetAll、GetDetail、Create、Update、Delete、**ResetPassword**）均需认证。
  - 权限由**拦截器做 method 级**区分：Create、ResetPassword 仅 admin；Update、Delete 需认证，normal 仅允许操作「当前用户自身」（在 usecase 内通过 `authctx.UserID(ctx)` 与请求中的 uuid 比对，非本人则返回 PermissionDenied）；GetAll、GetDetail 两角色均可调用（业务层可按需做数据范围控制）。
  - 创建/修改用户时的**密码与角色入参、本人改密、管理员重置密码**等业务规则见**第十节**。
- **Order 服务**（及未来其它业务服务）：
  - 所有方法均需认证；admin 与 normal 均可增删改查。
  - 数据级权限（如 normal 仅能操作自己创建的订单）在 **application usecase** 内通过 `authctx.UserID(ctx)` 做归属校验，与拦截器 method 级权限配合。
- **Role 服务**：见第九节；写操作仅 admin，normal 仅可读自己的角色列表。

实施时需在 `auth_middleware.go` 中维护「豁免方法列表」与「需 admin 的 FullMethod 集合」，并在 User/Role 等 usecase 中注入 `authctx` 做「本人/数据归属」校验，避免遗漏。

---

## 六、鉴权拦截器文件组织：独立 auth_middleware.go

### 6.1 结论：**单独文件更清晰**

- **推荐**：在 `internal/interface/gateway` 下新增 **`auth_middleware.go`**，专门实现 `AuthMiddleware(container *container.Container) grpc.UnaryServerInterceptor` 及其中用到的辅助函数（如解析 Bearer、豁免列表判断）。
- **理由**：
  - 单一职责：`grpc_middleware.go` 保留 Tracing/Logging 等与「认证无关」的横切逻辑；认证与 RBAC 相关逻辑集中在一处，便于维护与测试。
  - 可读性：新人或后续维护者能快速在 `auth_middleware.go` 中找到所有「谁需要认证、如何取 token、如何写 context」的规则。
  - 与 Go 社区「按职责分文件」的常见实践一致。

---

## 七、HTTP Gateway 中间件（可选补充）

### 7.1 结论：**不强制增加 HTTP 层鉴权中间件**

- **现状**：grpc-gateway 会把 HTTP 请求头中的 `Authorization` 自动透传到 gRPC metadata `authorization`，因此只要 gRPC 侧有 Auth 拦截器，HTTP 调用也会被正确鉴权。
- **推荐**：
  - **主防线**：仅依赖 gRPC 的 `AuthMiddleware` 即可，无需在 HTTP 层再解析 JWT。
  - **可选**：若希望统一在 HTTP 层做「请求日志、限流、审计」时区分「已带 Token / 未带 Token」，可增加一个**只做透传与打标**的轻量中间件（例如把是否存在 Authorization 写入 context），**不在此层做校验与 401**，避免与 gRPC 逻辑重复且易不一致。

因此方案采用「以 gRPC 鉴权拦截器为主、HTTP 层不重复鉴权」的清晰分工。

---

## 八、上下文传递与业务使用方式

### 8.1 设计目标

- 鉴权通过后，将「当前用户 ID、角色（及可选其它声明）」写入 context，供后续 gRPC handler 与 application 层使用，便于：
  - 权限判断（如是否 admin）；
  - 审计（记录操作人）；
  - 数据隔离（如只返回当前用户可见数据）。

### 8.2 推荐实现方式

- **包**：`internal/pkg/authctx`（与现有 pkg 风格一致，符合 Go 社区习惯）。
- **内容**：
  - 使用**私有类型**作为 context key，避免与第三方包冲突（Go 推荐做法）：
    - `type contextKey struct{}` 或 `type contextKey string`，key 如 `userContextKey`。
  - **写入**：`func WithUser(ctx context.Context, userID string, roles []string) context.Context`（多角色，便于扩展）。
  - **读取**：  
    - `func UserID(ctx context.Context) (string, bool)`  
    - `func Roles(ctx context.Context) ([]string, bool)`  
    - 可选：`func HasRole(ctx context.Context, role string) bool`、`func MustUserID(ctx context.Context) string`（无则 panic，仅用于确定已鉴权的路径）。
- **Auth 拦截器**：在验证 Access Token 通过后，从 Claims 取出 `userID`、`roles`，调用 `authctx.WithUser(ctx, userID, roles)` 得到新 context，再 `handler(newCtx, req)`。

这样业务侧统一通过 `authctx` 获取当前用户与角色列表，清晰且符合 Go 的 context 使用习惯。

---

## 九、权限控制与角色模型（RBAC）

### 9.1 需求摘要

- **角色**：至少两种——`admin`、`normal`。
- **权限**：
  - **admin**：对 user 表及未来其它业务数据（如 order）可增删改查；可管理「角色」与「用户-角色」关系。
  - **normal**：系统普通用户。仅可**修改自己的** user 信息，不可修改 user 表中其它用户的信息；对其它业务数据（如 order 及未来业务）可正常增删改查。
- **约束**：仅拥有 admin 角色的用户可对「其它用户」做增删改、对「角色」与「用户-角色」做增删改；normal 可读用户列表与详情，可改自己，可对 order 等业务数据增删改查。

### 9.2 数据模型与表结构（为 Migration 准备）

- **roles 表**（新建）：
  - `id`（主键，如 BIGSERIAL）
  - `code`（唯一，如 `admin`、`normal`）
  - `name`（展示名，如「管理员」「普通用户」）
  - `created_at` / `updated_at` / **`deleted_at`**（软删，支持角色增删改查四个基本接口）。
- **user_roles 表**（新建，多对多）：
  - `user_uuid`（FK → users.uuid）
  - `role_id`（FK → roles.id）
  - `created_at` / `updated_at` / **`deleted_at`**（软删，便于用户-角色关系的增删改查与审计）。
  - 主键为 `(user_uuid, role_id)`，或自增 id + 唯一约束。

两表均含 `deleted_at`，符合 Go 社区常见 GORM 软删与「角色/关联表」四类操作需求。

### 9.3 领域实体与仓储

- **实体**（清晰、便于维护）：
  - **`internal/domain/entity/role.go`**：Role（ID、Code、Name、CreatedAt、UpdatedAt、DeletedAt），对应 roles 表。
  - **`internal/domain/entity/user_role.go`**：UserRole（UserUUID、RoleID、CreatedAt、UpdatedAt、DeletedAt），对应 user_roles 表；可带关联 Role 用于查询「用户拥有的角色列表」。
- **Repository**：
  - **Role**：`GetByCode`、`GetByID`、`List`、`Create`、`Update`、`Delete`（软删）；仅 admin 可写。
  - **UserRole**：`GetRolesByUserUUID`、`AssignRoles`、`RevokeRole`、`ListByUserUUID` 等；仅 admin 可写用户-角色关系，normal 仅可读自己的角色列表（见 9.6）。
- 在 `internal/domain/repository` 中定义 `Role`、`UserRole` 接口，实现在 `internal/infrastructure/database`。

### 9.4 JWT Claims 中的角色（多对多）

- 在 Access Token 的 Claims 中加入 **`roles`**（复数），设计为**多对多**，便于以后扩展（如新增角色、一人多角色）。
- **Claims 结构示例**：`roles []string`（如 `["admin"]` 或 `["normal"]` 或 `["admin","normal"]`）。
- AuthUsecase.Login / Refresh 时，根据「用户-角色」表解析该用户的角色列表并写入 JWT；拦截器解析后将 `roles` 写入 `authctx.WithUser(ctx, userID, roles)`。
- 拦截器做 method 级权限时，通过 `authctx.HasRole(ctx, "admin")` 或遍历 `roles` 判断是否包含 admin。

### 9.5 授权判断位置与规则（仅拦截器做 method 级）

- **统一策略**：**仅在 gRPC 拦截器做 method 级权限**；数据级校验（如 normal 只能改自己的 user、订单归属）在 application usecase 内通过 `authctx.UserID(ctx)` 等完成。
- **规则表**（method 级）：

| 方法 / 资源 | admin | normal |
|-------------|-------|--------|
| UserService.Create | ✅ | ❌ |
| UserService.Update / Delete | ✅（可改任意用户） | ✅ 仅允许改**自己**（usecase 内校验 uuid == 当前用户） |
| UserService.ResetPassword | ✅（仅 admin，见第十节） | ❌ |
| UserService.GetAll / GetDetail | ✅ | ✅ |
| OrderService.*（及未来业务服务） | ✅ | ✅ |
| AuthService.Login / Refresh / Logout | 匿名 | 匿名 |
| RoleService 写操作（Create/Update/Delete 角色，Assign/Revoke 用户-角色） | ✅ | ❌ |
| RoleService 读操作（ListRoles、GetRole、GetUserRoles 等） | ✅ 可查任意 | ✅ **仅可读自己的角色列表**（见 9.6） |

- **实现方式**：在 `auth_middleware.go` 中维护：
  - 「需至少 admin 的 FullMethod 集合」：如 `user.UserService/Create`、`user.UserService/ResetPassword`、RoleService 的 Create/Update/Delete/AssignRoles/RevokeRole 等；若 context 中 roles 不包含 admin 则返回 `codes.PermissionDenied`。
  - UserService.Update/Delete 对 normal 放行，由 **user usecase** 内校验请求 uuid 是否等于 `authctx.UserID(ctx)`，否则返回 PermissionDenied。
  - RoleService 的「读自己的角色列表」在 **role usecase** 内限制：normal 只能查当前用户的角色，不能查他人。

### 9.6 角色与用户-角色的增删改查（role.proto）

- **Proto**：新增 **api/proto/role/role.proto**，定义 **RoleService**：
  - 角色 CRUD：ListRoles、GetRole、CreateRole、UpdateRole、DeleteRole。
  - 用户-角色：GetUserRoles（按 user_uuid 查）、AssignRolesToUser、RevokeRoleFromUser（或 SetUserRoles）。
- **权限**（与 9.5 一致）：
  - 写操作（Create/Update/Delete 角色，Assign/Revoke）**仅 admin**，在拦截器 method 级拒绝 normal。
  - **normal 仅可读自己的角色列表**：例如提供 `GetMyRoles` 或 `GetUserRoles` 且当请求的 user_uuid 与当前登录用户不一致时，若当前用户为 normal 则返回 PermissionDenied；admin 可查任意用户的角色。也可在 proto 层设计为「GetMyRoles」仅返回当前用户，避免传 uuid，更清晰。
- **Application**：`internal/application/role` 下实现 RoleUsecase，依赖 RoleRepository、UserRoleRepository；GetMyRoles（或 GetUserRoles 且校验本人）供 normal 调用；其它写操作与「查他人角色」仅 admin。
- **实施要点**：roles / user_roles 表均含 deleted_at；UserRole 独立实体；拦截器 + usecase 配合实现「admin 全量、normal 只读自己角色」。

---

## 十、用户创建、修改与密码/角色改造（含管理员重置密码）

在 JWT 鉴权与角色功能接入后，**至少** User 的创建与修改需做如下改造；并新增「管理员重置密码」能力，解决用户忘记密码场景。

### 10.1 用户创建（Create）

- **密码**：
  - 入参增加 **password**、**password_confirm**（或 `confirm_password`）；二者必填且需一致，否则返回 InvalidArgument。
  - 业务层使用 bcrypt 对 password 哈希后写入 `User.PasswordHash`，不入库明文。
- **角色**：
  - 入参支持**可选**的 **role_ids**（或 `role_codes`），创建用户时直接绑定角色；若传则写入 user_roles 表。
  - 不传则新用户无角色，后续可通过 **Role 管理服务**（AssignRolesToUser / SetUserRoles）维护用户-角色关系。
- **权限**：仅 admin 可调用 Create（见第九节）；Create 时由拦截器保证。

### 10.2 用户修改（Update）

- **基础信息**：继续支持 name、username、email 等字段的更新（按现有或扩展的 UpdateUserRequest）。
- **角色**：
  - 入参支持**可选**的 **role_ids**（或 `role_codes`）。若传入，则**覆盖**该用户当前角色清单（先删后增或全量替换 user_roles 中该 user_uuid 的关联）；若不传则不修改角色，仅更新其它字段。
- **修改自己的密码**（本人改密）：
  - 入参增加可选：**old_password**、**new_password**、**new_password_confirm**。
  - 若三者均传且非空：先校验 old_password 与库中 PasswordHash 一致，再校验 new_password == new_password_confirm，通过则用 bcrypt 哈希 new_password 更新 PasswordHash；任一校验失败返回业务错误（如 InvalidArgument 或 FailedPrecondition）。
  - 若未传改密相关字段，则不修改密码。
- **权限**：admin 可改任意用户；normal 仅可改自己（usecase 内 uuid == authctx.UserID(ctx)），且 normal 只能使用「修改自己的密码」逻辑，不能为他人改密或重置密码。

### 10.3 管理员重置密码（ResetPassword）

- **用途**：解决用户忘记密码问题；由 **admin** 角色用户直接为指定用户设置新密码，新密码可线下告知该用户。
- **接口**：
  - 在 **user.proto** 中新增 RPC：`ResetPassword(ResetPasswordRequest) returns (google.protobuf.Empty)`（或返回简单 message）。
  - **ResetPasswordRequest**：`user_uuid`（必填）、`new_password`、`new_password_confirm`；无需 old_password。
  - 业务层校验 new_password 与 confirm 一致，bcrypt 哈希后更新对应用户的 PasswordHash。
- **权限**：**仅 admin** 可调用；在 auth_middleware 中将 `user.UserService/ResetPassword` 列入「需 admin 的 FullMethod 集合」，normal 调用返回 PermissionDenied。
- **安全**：仅 admin 可操作；建议审计日志记录「谁在何时为哪一用户重置了密码」。

### 10.4 小结与 proto/user 变更要点

- **user.proto** 建议变更：
  - **CreateUserRequest**：增加 `password`、`password_confirm`；增加 `repeated string role_ids` 或 `repeated string role_codes`（可选）。
  - **UpdateUserRequest**：增加 `repeated string role_ids`（可选，覆盖式）；增加 `old_password`、`new_password`、`new_password_confirm`（可选，本人改密）。
  - **ResetPasswordRequest**：`string user_uuid`、`string new_password`、`string new_password_confirm`；对应 RPC `ResetPassword`。
- **User Usecase**：Create 时写 PasswordHash 与 user_roles；Update 时可选更新角色（覆盖）、可选校验 old_password 并更新密码；新增 ResetPassword 方法（仅更新 PasswordHash，由 handler 保证仅 admin 可调）。
- **规则表补充**：UserService.ResetPassword → 仅 admin。

---

## 十一、其它设计与规范（与 Go 社区实践对齐）

- **整体原则**：除前述各节已明确的设计外，其余实现细节（目录划分、接口定义位置、错误处理、命名、测试组织等）均按 Go 社区最佳实践与常见框架思路设计，保持结构清晰、易维护、可测试。

### 11.1 配置

- JWT、Redis 鉴权相关：在 `internal/config` 中集中增加字段（如 `JWTAccessSecret`、`JWTRefreshSecret`、`JWTAccessTTL`、`JWTRefreshTTL`、`RedisAuthDB`），从环境变量或 .env 加载，不散落魔法值。

### 11.2 错误与状态码

- 认证失败：gRPC 返回 `codes.Unauthenticated`，HTTP 层由 grpc-gateway 映射为 401。
- 授权失败：gRPC 返回 `codes.PermissionDenied`，映射为 403。
- 业务校验错误：继续使用现有 error_handler 与业务错误码，不混用 401/403。

### 11.3 安全

- 密码：仅存 bcrypt 哈希；登录、创建用户、修改密码、重置密码等接口请求/响应不记录明文密码（若日志记录 body，需对 password 相关字段脱敏）。
- Token：Access 仅短期；Refresh 存 Redis 白名单并支持撤销；登出时 Access/Refresh 的 jti 入黑名单，TTL 与 token 剩余有效期一致。

### 11.4 测试

- 单元测试：TokenManager、TokenStore、AuthUsecase（Login/Refresh/Logout，含 Username/Email 二选一）、authctx、Role/UserRole、User Create/Update/ResetPassword 业务规则。
- 集成测试：Login（用户名 / 邮箱两种方式）→ 带 Access 调用 User（Create 带密码与角色、Update 带角色与改密、ResetPassword）及 Order/Role 受保护接口 → 登出后旧 token 被拒；admin vs normal 对 User 创建/修改/重置密码的访问结果符合第九节与第十节规则。

### 11.5 目录与依赖关系小结

- **Proto**：`api/proto/auth`（含 LoginRequest username/email 二选一）、`api/proto/role`，与现有 `api/proto/user`（扩展 Create/Update 入参并新增 ResetPassword，见第十节）、`api/proto/health_check`（及未来 `api/proto/order` 等）并列。
- **Application**：`internal/application/auth`、`internal/application/role`，与 `user` 解耦；auth 仅依赖 UserRepository（及 TokenManager、TokenStore），Login 支持用户名或邮箱二选一；role 依赖 RoleRepository、UserRoleRepository；user usecase 实现 Create（密码+角色）、Update（角色+本人改密）、ResetPassword（仅 admin），user/order 等 usecase 内使用 authctx 做「本人/数据归属」校验。
- **Interface**：`internal/interface/grpc/auth`、`internal/interface/grpc/role`、现有 user、未来 order 等；`internal/interface/gateway` 下独立 `auth_middleware.go`，`server.go` 中注册 AuthService、RoleService 与 AuthMiddleware，User/Order 等全部经 AuthMiddleware（除豁免方法）。
- **Infrastructure**：`internal/infrastructure/auth`（JWT + Redis TokenStore）、`internal/infrastructure/cache`（Redis 客户端封装，可选）、`internal/infrastructure/database`（User/Role/UserRole 的 repository 与 migrations；roles、user_roles 含 deleted_at）。

---

## 十二、实施顺序建议（便于落地与复核）

1. **配置与依赖**：.env 与 config 增加 JWT/Redis 鉴权项；go.mod 增加 jwt、redis、bcrypt 等依赖。
2. **用户与密码**：User 实体与 users 表增加 password_hash（NOT NULL）；编写并执行 migration；UserRepository 仅实体多一列。
3. **角色与用户-角色**：新增 Role、**UserRole** 实体（含 deleted_at）；roles、user_roles 表及 migration（两表均含 deleted_at）；实现 RoleRepository、UserRoleRepository 与 RoleUsecase；normal 仅可读自己的角色列表（GetMyRoles 或 GetUserRoles 校验本人）。
4. **Infrastructure 鉴权**：Redis 客户端封装；TokenManager（JWT，Claims 含 **roles []string**）；TokenStore（黑名单 + Refresh 白名单）。
5. **Auth 用例**：实现 AuthUsecase（Login/Refresh/Logout），**LoginRequest 支持 Username/Email 二选一**（见第三节），Login 时查用户角色列表并写入 Token Claims 的 **roles**。
6. **authctx**：实现 `internal/pkg/authctx`（WithUser(ctx, userID, roles)、Roles、HasRole、UserID），供拦截器写入、业务层读取。
7. **Proto 与 gRPC**：新增 auth.proto（**LoginRequest 含 username、email 可选，password 必填**）、AuthService 与 auth handler；新增 role.proto、RoleService 与 role handler（含 GetMyRoles）；**扩展 user.proto**：CreateUserRequest 增加 password/password_confirm、可选 role_ids；UpdateUserRequest 增加可选 role_ids、可选 old_password/new_password/new_password_confirm；新增 ResetPassword RPC 与 ResetPasswordRequest（见第十节）；在 gateway 注册服务与 Handler。
8. **鉴权与权限拦截器**：实现 `auth_middleware.go`（认证 + **仅拦截器做 method 级权限**：需 admin 的 FullMethod 集合含 Create、**ResetPassword**，User Update/Delete 对 normal 放行由 usecase 校验本人），在 `server.go` 中 ChainUnaryInterceptor 加入 AuthMiddleware。
9. **User 创建/修改/重置密码**：User Usecase 实现 Create（密码+确认、写 PasswordHash、可选写 user_roles）、Update（可选角色覆盖、可选本人改密校验 old_password 后更新 PasswordHash）、**ResetPassword**（仅 admin，直接设新密码）；见第十节。
10. **User / Order 等业务整改**：User 用例内 Update/Delete 对 normal 做「仅允许改自己」校验（uuid == authctx.UserID(ctx)）；Order 及未来业务服务全部经 AuthMiddleware，数据归属在 usecase 内按 authctx 处理；确保无遗漏。
11. **Container**：注入 Redis、TokenManager、TokenStore、AuthUsecase、RoleUsecase 及 Auth/Role/User 的 gRPC handler 所需依赖。
12. **测试与联调**：Login（用户名/邮箱二选一）、刷新、登出；User Create（密码+角色）、Update（角色+本人改密）、ResetPassword（admin）；admin/normal 对 User/Order/Role 的访问结果符合第九节规则表与第十节；401/403 与预期一致。

---

## 十三、文档修订与确认

- 本文档已按「normal 为系统普通用户」「password 必填、无存量兼容」「User/Order 等鉴权与权限整改」「roles/user_roles 与 UserRole 实体含 deleted_at」「JWT Claims 用 roles 多对多」「仅拦截器做 method 级权限」「normal 只读自己角色列表」以及**LoginRequest Username/Email 二选一**、**用户创建/修改的密码与角色入参、本人改密、管理员重置密码（ResetPassword）**等要求完成核查与完善；其余设计均按 Go 社区最佳实践对齐。
- 若你确认无遗漏且逻辑清晰，可按第十二节顺序实施，并在实施过程中对本文档做小版本修订（如具体 migration 文件名、某处接口签名最终确定等），保持设计与代码一致。

**方案核查结论**：已对全文做最终核查，未发现遗漏或待确认项。Login/User Create·Update·ResetPassword、角色与权限、拦截器与 authctx、实施顺序及复核清单均已明确，可直接按第十二节实施。

**复核核查清单（可逐项勾选）**  
□ Login：Username / Email 二选一，Password 必填（第三节、第四节）  
□ User Create：password + password_confirm，可选 role_ids；PasswordHash 存储（第十节、user.proto）  
□ User Update：可选 role_ids（覆盖）、可选 old_password/new_password/new_password_confirm（本人改密）（第十节）  
□ User ResetPassword：仅 admin，user_uuid + new_password + new_password_confirm（第十节、规则表 9.5）  
□ Auth 豁免、需 admin 的 FullMethod（含 Create、ResetPassword）、User Update/Delete 本人校验（5.3、9.5）  
□ roles / user_roles 表与 UserRole 实体含 deleted_at（9.2、9.3）  
□ JWT Claims 为 roles []string；authctx 支持 Roles/HasRole（8.2、9.4）  
□ 实施顺序含 Auth 二选一、user.proto 扩展、ResetPassword、User 创建/修改/重置逻辑（第十二节）
