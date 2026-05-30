package main

import (
	"fmt"
	"log"
	"time"

	// 导入 GORM 和 SQLite 驱动
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// ========== 定义模型 ==========

// User 模型：表示用户表
// GORM 会将这个结构体映射到数据库表
type User struct {
	ID        uint           `gorm:"primaryKey"`           // 主键，GORM 会自动设置为自增
	Name      string         `gorm:"size:100"`             // 姓名，最大长度 100
	Email     string         `gorm:"size:200;uniqueIndex"` // 邮箱，唯一索引
	Age       int            // 年龄
	CreatedAt time.Time      // 创建时间，GORM 自动管理
	UpdatedAt time.Time      // 更新时间，GORM 自动管理
	DeletedAt gorm.DeletedAt `gorm:"index"` // 软删除，GORM 自动管理
}

// TableName 指定表名
// 默认情况下，GORM 会将结构体名转换为复数形式（User -> users）
// 如果需要自定义表名，可以实现这个方法
func (User) TableName() string {
	return "users"
}

// ========== CRUD 操作 ==========

// CreateUser 创建用户
// 参数：name（姓名）、email（邮箱）、age（年龄）
// 返回：创建的用户对象和可能的错误
func CreateUser(db *gorm.DB, name, email string, age int) (*User, error) {
	// 创建用户对象
	user := User{
		Name:  name,
		Email: email,
		Age:   age,
	}

	// 使用 Create 方法插入数据库
	// GORM 会自动处理 CreatedAt 和 UpdatedAt
	result := db.Create(&user)

	// 检查是否有错误
	if result.Error != nil {
		return nil, result.Error
	}

	// 返回创建的用户（包含自动生成的 ID）
	return &user, nil
}

// GetUserByID 根据 ID 获取用户
// 参数：id（用户 ID）
// 返回：用户对象和可能的错误
func GetUserByID(db *gorm.DB, id uint) (*User, error) {
	var user User

	// 使用 First 方法根据主键查询
	// 如果找不到，GORM 会返回 ErrRecordNotFound 错误
	result := db.First(&user, id)

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

// GetAllUsers 获取所有用户
// 返回：用户列表和可能的错误
func GetAllUsers(db *gorm.DB) ([]User, error) {
	var users []User

	// 使用 Find 方法查询所有记录
	// Find 会查询所有符合条件的记录
	result := db.Find(&users)

	if result.Error != nil {
		return nil, result.Error
	}

	return users, nil
}

// UpdateUser 更新用户信息
// 参数：id（用户 ID）、name（新姓名）、email（新邮箱）、age（新年龄）
// 返回：可能的错误
func UpdateUser(db *gorm.DB, id uint, name, email string, age int) error {
	// 使用 Updates 方法更新记录
	// Updates 只会更新指定的字段，但不会清空未提供的字段
	result := db.Model(&User{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name":  name,
		"email": email,
		"age":   age,
	})

	if result.Error != nil {
		return result.Error
	}

	// 检查是否找到了要更新的记录
	if result.RowsAffected == 0 {
		return fmt.Errorf("未找到 ID 为 %d 的用户", id)
	}

	return nil
}

// DeleteUser 删除用户（软删除）
// 参数：id（用户 ID）
// 返回：可能的错误
func DeleteUser(db *gorm.DB, id uint) error {
	// 使用 Delete 方法删除记录
	// 由于模型中定义了 DeletedAt，这是软删除
	// 软删除不会真正删除记录，只是设置 DeletedAt 字段
	result := db.Delete(&User{}, id)

	if result.Error != nil {
		return result.Error
	}

	// 检查是否找到了要删除的记录
	if result.RowsAffected == 0 {
		return fmt.Errorf("未找到 ID 为 %d 的用户", id)
	}

	return nil
}

// ========== 事务处理 ==========

// TransferUserOwnership 转移用户所有权（演示事务）
// 参数：db（数据库连接）、fromID（原所有者 ID）、toID（新所有者 ID）、userName（用户名）
// 返回：可能的错误
func TransferUserOwnership(db *gorm.DB, fromID, toID uint, userName string) error {
	// 开始事务
	// Begin 会创建一个新的事务
	// tx 是事务对象，后续的操作都在这个事务中执行
	tx := db.Begin()

	// 确保事务会被回滚或提交
	// defer 会在函数返回前执行
	defer func() {
		// 如果事务还未结束（既未提交也未回滚），则回滚
		if r := recover(); r != nil {
			tx.Rollback()
			log.Printf("发生 panic，事务已回滚：%v", r)
		}
	}()

	// 1. 验证原所有者存在
	var fromUser User
	if err := tx.First(&fromUser, fromID).Error; err != nil {
		tx.Rollback() // 回滚事务
		return fmt.Errorf("原所有者不存在：%v", err)
	}

	// 2. 验证新所有者存在
	var toUser User
	if err := tx.First(&toUser, toID).Error; err != nil {
		tx.Rollback() // 回滚事务
		return fmt.Errorf("新所有者不存在：%v", err)
	}

	// 3. 模拟一个可能失败的操作
	// 这里假设如果用户名包含"test"，则操作失败
	if userName == "test" {
		tx.Rollback() // 回滚事务
		return fmt.Errorf("用户名不能是 test")
	}

	// 4. 更新用户信息（模拟所有权转移）
	if err := tx.Model(&User{}).Where("id = ?", fromID).Update("name", fromUser.Name+"（已转移）").Error; err != nil {
		tx.Rollback() // 回滚事务
		return fmt.Errorf("更新原所有者失败：%v", err)
	}

	if err := tx.Model(&User{}).Where("id = ?", toID).Update("name", toUser.Name+"（新所有者）").Error; err != nil {
		tx.Rollback() // 回滚事务
		return fmt.Errorf("更新新所有者失败：%v", err)
	}

	// 5. 提交事务
	// Commit 会提交事务中的所有操作
	// 如果提交失败，所有操作都会回滚
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交事务失败：%v", err)
	}

	log.Printf("用户 %s 的所有权已从 %d 转移到 %d", userName, fromID, toID)
	return nil
}

// ========== 主函数 ==========

func main() {
	fmt.Println("========================================")
	fmt.Println("   Go 语言学习与实践 - 第 3 周")
	fmt.Println("   GORM 数据库操作")
	fmt.Println("========================================\n")

	// ========== 连接数据库 ==========
	fmt.Println("--- 连接数据库 ---")

	// 使用 SQLite 数据库
	// SQLite 是一个文件数据库，不需要安装额外的数据库服务器
	// "test.db" 是数据库文件名
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库连接失败：%v", err)
	}

	// 自动迁移表结构
	// AutoMigrate 会根据模型定义创建或更新表结构
	// 如果表不存在，会创建表
	// 如果表已存在但结构不同，会更新表（只添加字段，不会删除字段）
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatalf("数据库迁移失败：%v", err)
	}

	fmt.Println("✓ 数据库连接成功")
	fmt.Println("✓ 表结构已创建\n")

	// ========== CRUD 操作演示 ==========
	fmt.Println("--- CRUD 操作演示 ---\n")

	// 1. 创建用户
	fmt.Println("1. 创建用户")
	user1, err := CreateUser(db, "张三", "zhangsan@example.com", 25)
	if err != nil {
		log.Fatalf("创建用户失败：%v", err)
	}
	fmt.Printf("✓ 创建成功：ID=%d, Name=%s, Email=%s, Age=%d\n", user1.ID, user1.Name, user1.Email, user1.Age)

	user2, err := CreateUser(db, "李四", "lisi@example.com", 30)
	if err != nil {
		log.Fatalf("创建用户失败：%v", err)
	}
	fmt.Printf("✓ 创建成功：ID=%d, Name=%s, Email=%s, Age=%d\n", user2.ID, user2.Name, user2.Email, user2.Age)

	user3, err := CreateUser(db, "王五", "wangwu@example.com", 28)
	if err != nil {
		log.Fatalf("创建用户失败：%v", err)
	}
	fmt.Printf("✓ 创建成功：ID=%d, Name=%s, Email=%s, Age=%d\n\n", user3.ID, user3.Name, user3.Email, user3.Age)

	// 2. 查询单个用户
	fmt.Println("2. 查询单个用户")
	foundUser, err := GetUserByID(db, user1.ID)
	if err != nil {
		log.Fatalf("查询用户失败：%v", err)
	}
	fmt.Printf("✓ 查询成功：ID=%d, Name=%s, Email=%s, Age=%d\n\n", foundUser.ID, foundUser.Name, foundUser.Email, foundUser.Age)

	// 3. 查询所有用户
	fmt.Println("3. 查询所有用户")
	allUsers, err := GetAllUsers(db)
	if err != nil {
		log.Fatalf("查询所有用户失败：%v", err)
	}
	fmt.Printf("✓ 查询成功，共 %d 个用户：\n", len(allUsers))
	for _, u := range allUsers {
		fmt.Printf("  - ID=%d, Name=%s, Email=%s, Age=%d\n", u.ID, u.Name, u.Email, u.Age)
	}
	fmt.Println()

	// 4. 更新用户
	fmt.Println("4. 更新用户")
	err = UpdateUser(db, user1.ID, "张三（已更新）", "zhangsan_updated@example.com", 26)
	if err != nil {
		log.Fatalf("更新用户失败：%v", err)
	}
	fmt.Println("✓ 更新成功\n")

	// 5. 软删除用户
	fmt.Println("5. 软删除用户")
	err = DeleteUser(db, user2.ID)
	if err != nil {
		log.Fatalf("删除用户失败：%v", err)
	}
	fmt.Println("✓ 删除成功（软删除）\n")

	// 6. 查询所有用户（软删除的用户不会出现）
	fmt.Println("6. 再次查询所有用户（软删除的用户不会出现）")
	allUsersAfterDelete, err := GetAllUsers(db)
	if err != nil {
		log.Fatalf("查询所有用户失败：%v", err)
	}
	fmt.Printf("✓ 查询成功，共 %d 个用户：\n", len(allUsersAfterDelete))
	for _, u := range allUsersAfterDelete {
		fmt.Printf("  - ID=%d, Name=%s, Email=%s, Age=%d\n", u.ID, u.Name, u.Email, u.Age)
	}
	fmt.Println()

	// ========== 事务演示 ==========
	fmt.Println("--- 事务演示 ---\n")

	// 创建两个用户用于事务演示
	user4, _ := CreateUser(db, "用户A", "usera@example.com", 35)
	user5, _ := CreateUser(db, "用户B", "userb@example.com", 40)

	// 成功的事务
	fmt.Println("1. 成功的事务")
	err = TransferUserOwnership(db, user4.ID, user5.ID, "normal")
	if err != nil {
		log.Printf("✗ 事务失败：%v\n", err)
	} else {
		fmt.Println("✓ 事务成功\n")
	}

	// 失败的事务
	fmt.Println("2. 失败的事务（用户名是 test）")
	err = TransferUserOwnership(db, user5.ID, user4.ID, "test")
	if err != nil {
		fmt.Printf("✗ 事务失败（预期行为）：%v\n", err)
	} else {
		fmt.Println("✓ 事务成功\n")
	}

	// 查询最终状态
	fmt.Println("3. 查询最终状态")
	finalUsers, _ := GetAllUsers(db)
	fmt.Printf("✓ 当前共有 %d 个用户：\n", len(finalUsers))
	for _, u := range finalUsers {
		fmt.Printf("  - ID=%d, Name=%s, Email=%s, Age=%d\n", u.ID, u.Name, u.Email, u.Age)
	}

	fmt.Println("\n========================================")
	fmt.Println("   所有操作完成！")
	fmt.Println("   数据库文件：test.db")
	fmt.Println("========================================")
}
