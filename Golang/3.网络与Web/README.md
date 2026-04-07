# 网络与 Web

> Phase 2 核心内容：掌握 Go Web 开发的基础和核心模式。

## 章节目录

- [x] [01 - net/http 源码分析](01-net-http源码分析.md) — Handler 接口、ServeMux、请求处理流程、连接管理
- [x] [02 - RESTful API 设计](02-RESTful-API设计.md) — REST 原则、状态码、统一响应格式、分页
- [x] [03 - 中间件模式](03-中间件模式.md) — 洋葱模型、Logger/CORS/Auth/Recovery 中间件
- [x] [04 - 数据库交互 (GORM)](04-数据库交互(GORM).md) — database/sql、GORM CRUD、关联、事务、Scope
- [x] [05 - 认证与安全](05-认证与安全.md) — JWT、bcrypt、SQL 注入防护、RBAC

## 练习代码

- [rest_api_server](code/rest_api_server/) — 纯 net/http 手写 RESTful API 服务（CRUD + 中间件 + 分页）

## 项目实战

- [并发爬虫](../projects/concurrent-crawler/) — 综合并发 + 网络
- [API Gateway](../projects/api-gateway/) — Phase 3 项目
