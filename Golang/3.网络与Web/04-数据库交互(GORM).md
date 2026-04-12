---
tags:
  - golang
  - 网络Web
  - GORM
  - 数据库
  - SQL
  - ORM
aliases:
  - 数据库交互
  - Go GORM
  - Go 数据库
  - Go database/sql
phase: 2
---

# 04 - 数据库交互 (GORM)

> **学习目标**：掌握 Go 中数据库操作的两种方式（database/sql 和 GORM），理解连接池管理和最佳实践。

> [!info] 🔗 关联知识
> - 模型定义 → [[05-Struct与方法|Struct 标签]]
> - Context → [[04-Context机制|QueryRowContext]]
> - 错误处理 → [[03-错误处理|sql.ErrNoRows]]
> - 连接池 → [[03-sync包详解|sync.Pool 对比]]
> - API 层 → [[02-RESTful-API设计]]
> - 安全 → [[05-认证与安全|SQL 注入防护]]

---

## 一、database/sql 标准库

### 1.1 基本概念

```go
import (
    "database/sql"
    _ "github.com/lib/pq"  // PostgreSQL 驱动（匿名导入，注册驱动）
)

// 打开连接（实际上是创建连接池）
db, err := sql.Open("postgres", "host=localhost port=5432 dbname=myapp sslmode=disable")
if err != nil {
    log.Fatal(err)
}
defer db.Close()

// 验证连接
if err := db.Ping(); err != nil {
    log.Fatal(err)
}

// 配置连接池
db.SetMaxOpenConns(25)                // 最大打开连接数
db.SetMaxIdleConns(10)                // 最大空闲连接数
db.SetConnMaxLifetime(5 * time.Minute) // 连接最大生命周期
db.SetConnMaxIdleTime(3 * time.Minute) // 空闲连接最大生命周期
```

### 1.2 CRUD 操作

```go
// 查询单行
var user User
err := db.QueryRowContext(ctx,
    "SELECT id, name, email FROM users WHERE id = $1", id,
).Scan(&user.ID, &user.Name, &user.Email)
if err == sql.ErrNoRows {
    // 没有找到
} else if err != nil {
    // 其他错误
}

// 查询多行
rows, err := db.QueryContext(ctx,
    "SELECT id, name, email FROM users WHERE age > $1", 18)
if err != nil {
    return err
}
defer rows.Close()

var users []User
for rows.Next() {
    var u User
    if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
        return err
    }
    users = append(users, u)
}
if err := rows.Err(); err != nil {
    return err  // 迭代过程中的错误
}

// 插入
result, err := db.ExecContext(ctx,
    "INSERT INTO users (name, email) VALUES ($1, $2)",
    "Alice", "alice@example.com")
id, _ := result.LastInsertId()    // MySQL
affected, _ := result.RowsAffected()

// 事务
tx, err := db.BeginTx(ctx, nil)
if err != nil {
    return err
}
defer tx.Rollback()  // 如果没有 Commit，会 Rollback

_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance - $1 WHERE id = $2", amount, fromID)
if err != nil {
    return err
}
_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance + $1 WHERE id = $2", amount, toID)
if err != nil {
    return err
}

return tx.Commit()
```

---

## 二、GORM 入门

### 2.1 模型定义

```go
import "gorm.io/gorm"

type User struct {
    gorm.Model            // 嵌入: ID, CreatedAt, UpdatedAt, DeletedAt
    Name     string       `gorm:"type:varchar(100);not null"`
    Email    string       `gorm:"type:varchar(255);uniqueIndex"`
    Age      int          `gorm:"default:0"`
    Profile  Profile      `gorm:"foreignKey:UserID"`      // Has One
    Orders   []Order      `gorm:"foreignKey:UserID"`      // Has Many
}

type Profile struct {
    ID     uint
    UserID uint   `gorm:"uniqueIndex"`
    Bio    string `gorm:"type:text"`
    Avatar string
}

type Order struct {
    ID     uint
    UserID uint
    Amount float64
    Status string `gorm:"type:varchar(20);default:'pending'"`
}
```

### 2.2 连接与配置

```go
import (
    "gorm.io/driver/sqlite"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

// SQLite
db, err := gorm.Open(sqlite.Open("app.db"), &gorm.Config{})

// PostgreSQL
dsn := "host=localhost user=root password=root dbname=myapp port=5432 sslmode=disable"
db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
    Logger: logger.Default.LogMode(logger.Info), // 打印 SQL
})

// 自动迁移
db.AutoMigrate(&User{}, &Profile{}, &Order{})
```

### 2.3 CRUD 操作

```go
// === 创建 ===
user := User{Name: "Alice", Email: "alice@example.com", Age: 25}
result := db.Create(&user)
// user.ID 被自动设置
// result.Error → 错误信息
// result.RowsAffected → 影响的行数

// 批量创建
users := []User{{Name: "Bob"}, {Name: "Charlie"}}
db.Create(&users)

// === 查询 ===
// 主键查询
var user User
db.First(&user, 1)             // WHERE id = 1
db.First(&user, "id = ?", 1)

// 条件查询
db.Where("name = ?", "Alice").First(&user)
db.Where("age > ? AND name LIKE ?", 18, "%ali%").Find(&users)

// 选择字段
db.Select("name", "email").Find(&users)

// 排序 + 分页
db.Order("created_at desc").Offset(10).Limit(20).Find(&users)

// 计数
var count int64
db.Model(&User{}).Where("age > ?", 18).Count(&count)

// === 更新 ===
db.Model(&user).Update("name", "NewName")
db.Model(&user).Updates(User{Name: "NewName", Age: 30})
db.Model(&user).Updates(map[string]interface{}{"name": "NewName", "age": 30})

// === 删除 ===
db.Delete(&user, 1)     // 软删除（如果有 gorm.Model）
db.Unscoped().Delete(&user, 1)  // 硬删除
```

### 2.4 关联查询

```go
// 预加载关联
var user User
db.Preload("Profile").Preload("Orders").First(&user, 1)

// 条件预加载
db.Preload("Orders", "status = ?", "paid").Find(&users)

// 嵌套预加载
db.Preload("Orders.Items").Find(&users)

// Joins（内连接）
db.Joins("Profile").Find(&users)
```

### 2.5 事务

```go
// 方式1：自动事务
err := db.Transaction(func(tx *gorm.DB) error {
    if err := tx.Create(&user).Error; err != nil {
        return err  // 返回错误会自动回滚
    }
    if err := tx.Create(&order).Error; err != nil {
        return err
    }
    return nil  // 返回 nil 自动提交
})

// 方式2：手动事务
tx := db.Begin()
defer func() {
    if r := recover(); r != nil {
        tx.Rollback()
    }
}()

if err := tx.Create(&user).Error; err != nil {
    tx.Rollback()
    return err
}
tx.Commit()
```

---

## 三、GORM 高级特性

### 3.1 Hooks（钩子）

```go
// 在创建/更新/删除前后执行逻辑
func (u *User) BeforeCreate(tx *gorm.DB) error {
    u.ID = uuid.New().ID()
    return nil
}

func (u *User) AfterCreate(tx *gorm.DB) error {
    log.Printf("User created: %d", u.ID)
    return nil
}

// 可用的 Hook:
// BeforeSave, AfterSave
// BeforeCreate, AfterCreate
// BeforeUpdate, AfterUpdate
// BeforeDelete, AfterDelete
// AfterFind
```

### 3.2 Scope（作用域）

```go
// 可复用的查询条件
func Active(db *gorm.DB) *gorm.DB {
    return db.Where("active = ?", true)
}

func AgeOver(age int) func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        return db.Where("age > ?", age)
    }
}

func Paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        offset := (page - 1) * pageSize
        return db.Offset(offset).Limit(pageSize)
    }
}

// 使用
db.Scopes(Active, AgeOver(18), Paginate(1, 20)).Find(&users)
```

---

## 四、database/sql vs GORM

| 特性 | database/sql | GORM |
|------|-------------|------|
| 学习曲线 | 低 | 中 |
| 性能 | 最优 | 有反射开销 |
| SQL 控制 | 完全控制 | 抽象层 |
| 迁移 | 手动 | AutoMigrate |
| 关联 | 手动 JOIN | Preload |
| 适用场景 | 性能敏感/简单查询 | 快速开发/复杂业务 |

---

## 五、思考与练习

### 💻 编码练习

```go
// 练习1：用 database/sql 实现 User CRUD
// 练习2：用 GORM 实现相同功能，对比代码量
// 练习3：实现一个 Repository 模式
// type UserRepository interface {
//     FindByID(ctx context.Context, id uint) (*User, error)
//     FindAll(ctx context.Context, opts ...QueryOption) ([]User, int64, error)
//     Create(ctx context.Context, user *User) error
//     Update(ctx context.Context, user *User) error
//     Delete(ctx context.Context, id uint) error
// }
```

---

## 六、面试高频考点

**Q1: GORM 和 database/sql 怎么选？**

**A**: 简单 CRUD + 快速开发用 GORM（自动建表、关联查询方便）。高性能场景/复杂 SQL 用 database/sql + sqlx（更可控、无反射开销）。大项目推荐 Repository 模式封装，底层实现可切换。

**Q2: GORM 的 N+1 查询问题怎么解决？**

**A**: GORM 默认懒加载关联，遍历时每条记录触发一次查询。解决：用 `Preload("关联名")` 预加载，一次查询加载所有关联数据。嵌套关联用 `Preload("Orders.Items")`。

**Q3: 数据库连接池怎么配置？**

**A**: `db.DB()` 获取底层 `*sql.DB`，设置 `SetMaxOpenConns`（最大打开连接数）、`SetMaxIdleConns`（最大空闲连接数）、`SetConnMaxLifetime`（连接最大存活时间）。连接数通常设为 CPU 核数 × 2 + 磁盘数。

**Q4: 事务中出错了怎么办？**

**A**: 推荐用 `db.Transaction(func(tx *gorm.DB) error {...})` 自动处理——回调返回 error 自动回滚，返回 nil 自动提交。手动方式需要 `defer tx.Rollback()` + 成功后 `tx.Commit()`。

**Q5: SQL 注入怎么防？GORM 安全吗？**

**A**: GORM 的 Where/Find 等方法默认使用参数化查询（`?` 占位符），不会拼接 SQL，天然防注入。**危险操作**：`db.Where("name = " + input)` 字符串拼接、`db.Raw()` 中手写 SQL 不用 `?`。

---

## 导航

⬅️ 上一篇 [[03-中间件模式]] ｜ ➡️ 下一篇 [[05-认证与安全]] ｜ 🏠 [[Golang README|Go 学习路线图]]
