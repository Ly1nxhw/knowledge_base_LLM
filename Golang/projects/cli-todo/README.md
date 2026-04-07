# CLI TODO 管理器

> **Phase 1 项目**：通过实现一个命令行 TODO 管理工具，综合练习 Go 语言基础。

## 功能特性

- ✅ 添加任务
- ✅ 列出所有任务
- ✅ 标记任务完成
- ✅ 删除任务
- ✅ 数据持久化（JSON 文件）
- ✅ 彩色终端输出

## 使用方法

```bash
# 编译
go build -o todo.exe .

# 使用
todo add "学习 Go 类型系统"
todo add "完成 Slice 练习"
todo list
todo done 1
todo delete 2
todo list
```

## 涵盖知识点

| 知识点 | 应用 |
|--------|------|
| 类型系统 | Task struct 定义 |
| 错误处理 | 文件读写、参数校验 |
| Slice | 任务列表管理 |
| Struct/方法 | Task 和 TodoList 类型 |
| 文件 I/O | JSON 持久化 |
| 标准库 | os、encoding/json、fmt |
