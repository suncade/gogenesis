# 第 3 周实践练习

## 练习内容
练习如何使用 GORM 进行数据库操作，包括：

1. **模型定义**
   - 使用 GORM tag 定义数据库字段
   - 自动管理创建时间和更新时间
   - 软删除功能

2. **CRUD 操作**
   - Create：创建记录
   - Read：查询单个和多个记录
   - Update：更新记录
   - Delete：软删除记录

3. **事务处理**
   - 开始事务
   - 提交和回滚
   - 错误处理

## 运行方式

### 1. 进入目录
```bash
cd practice/week3
```

### 2. 下载依赖
```bash
go mod download
go mod tidy
```

### 3. 运行程序
```bash
go run main.go
```

### 4. 查看数据库
程序运行后会生成 `test.db` 文件，这是 SQLite 数据库文件。

可以使用 SQLite 客户端查看数据库内容，或者修改代码添加查询逻辑。

## 代码说明

### User 模型
```go
type User struct {
    ID        uint      `gorm:"primaryKey"` // 主键，自增
    Name      string    `gorm:"size:100"`  // 姓名，最大长度 100
    Email     string    `gorm:"size:200;uniqueIndex"` // 邮箱，唯一索引
    Age       int                           // 年龄
    CreatedAt time.Time                    // 创建时间，自动管理
    UpdatedAt time.Time                    // 更新时间，自动管理
    DeletedAt gorm.DeletedAt `gorm:"index"` // 软删除，自动管理
}
```

### CRUD 操作

**CreateUser**：创建用户
- 创建 User 对象
- 使用 `db.Create(&user)` 插入数据库
- 返回创建的用户（包含自动生成的 ID）

**GetUserByID**：根据 ID 查询用户
- 使用 `db.First(&user, id)` 查询单条记录
- 如果未找到，返回 `ErrRecordNotFound` 错误

**GetAllUsers**：查询所有用户
- 使用 `db.Find(&users)` 查询所有记录
- 返回用户列表

**UpdateUser**：更新用户
- 使用 `db.Model(&User{}).Where("id = ?", id).Updates(...)` 更新记录
- 只更新指定的字段

**DeleteUser**：删除用户（软删除）
- 使用 `db.Delete(&User{}, id)` 删除记录
- 由于模型中定义了 `DeletedAt`，这是软删除
- 软删除不会真正删除记录，只是设置 `DeletedAt` 字段

### 事务处理

**TransferUserOwnership**：转移用户所有权
- 使用 `db.Begin()` 开始事务
- 在事务中执行多个操作
- 如果任何操作失败，使用 `tx.Rollback()` 回滚事务
- 如果所有操作成功，使用 `tx.Commit()` 提交事务
- 使用 `defer` 和 `recover()` 确保 panic 时事务会被回滚

## 学习要点

### 1. GORM 模型定义
- `primaryKey`：指定主键
- `size:n`：指定字段最大长度
- `uniqueIndex`：创建唯一索引
- `index`：创建普通索引

### 2. 自动字段
- `CreatedAt`：创建时间，自动设置
- `UpdatedAt`：更新时间，自动更新
- `DeletedAt`：软删除时间，自动设置

### 3. CRUD 操作
```go
// 创建
db.Create(&user)

// 查询（单个）
db.First(&user, id)

// 查询（多个）
db.Find(&users)

// 更新
db.Model(&User{}).Where("id = ?", id).Updates(map[string]interface{}{...})

// 删除（软删除）
db.Delete(&User{}, id)
```

### 4. 事务处理
```go
// 开始事务
tx := db.Begin()

// 执行操作
tx.Create(&user)
tx.Update(&user)

// 提交或回滚
if err != nil {
    tx.Rollback()
} else {
    tx.Commit()
}
```

### 5. 软删除
- 软删除不会真正删除记录
- 只设置 `DeletedAt` 字段为当前时间
- 查询时会自动过滤软删除的记录
- 可以使用 `Unscoped()` 查询软删除的记录

## 数据库迁移

程序启动时会自动执行：
```go
db.AutoMigrate(&User{})
```

这会：
- 如果表不存在，创建表
- 如果表已存在但结构不同，更新表（只添加字段，不会删除字段）

## 注意事项

1. **SQLite 数据库**：这是一个文件数据库，不需要安装数据库服务器
2. **软删除**：默认情况下，GORM 会自动过滤软删除的记录
3. **事务**：确保所有操作要么全部成功，要么全部失败
4. **错误处理**：检查每个操作的返回值，处理可能的错误