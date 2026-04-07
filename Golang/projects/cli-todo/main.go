// CLI TODO 管理器 — Go Phase 1 综合项目
//
// 功能：添加、列出、完成、删除任务，JSON 文件持久化
// 知识点：struct, slice, 错误处理, 文件 I/O, JSON
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// ============================================================
// 颜色常量（ANSI escape codes）
// ============================================================

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorGray   = "\033[90m"
	colorBold   = "\033[1m"
	strikethrough = "\033[9m"
)

// ============================================================
// Task 任务类型
// ============================================================

// Task 表示一个 TODO 任务
type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Done        bool      `json:"done"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// String 格式化任务为终端显示
func (t Task) String() string {
	status := colorRed + "✗" + colorReset
	title := t.Title
	timeInfo := colorGray + t.CreatedAt.Format("01/02 15:04") + colorReset

	if t.Done {
		status = colorGreen + "✓" + colorReset
		title = colorGray + strikethrough + t.Title + colorReset
		if t.CompletedAt != nil {
			timeInfo = colorGray + "完成于 " + t.CompletedAt.Format("01/02 15:04") + colorReset
		}
	}

	return fmt.Sprintf("  %s [%s] %s  %s", colorBold+strconv.Itoa(t.ID)+colorReset, status, title, timeInfo)
}

// ============================================================
// TodoList 任务列表
// ============================================================

// TodoList 管理任务列表
type TodoList struct {
	Tasks    []Task `json:"tasks"`
	NextID   int    `json:"next_id"`
	FilePath string `json:"-"` // 不序列化
}

// NewTodoList 创建 TodoList 并从文件加载数据
func NewTodoList(filePath string) (*TodoList, error) {
	tl := &TodoList{
		Tasks:    make([]Task, 0),
		NextID:   1,
		FilePath: filePath,
	}

	// 尝试从文件加载
	if err := tl.load(); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("loading todo list: %w", err)
		}
		// 文件不存在是正常的（首次使用）
	}

	return tl, nil
}

// load 从 JSON 文件加载任务
func (tl *TodoList) load() error {
	data, err := os.ReadFile(tl.FilePath)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(data, tl); err != nil {
		return fmt.Errorf("parsing todo file: %w", err)
	}

	return nil
}

// save 将任务保存到 JSON 文件
func (tl *TodoList) save() error {
	data, err := json.MarshalIndent(tl, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding todo list: %w", err)
	}

	if err := os.WriteFile(tl.FilePath, data, 0644); err != nil {
		return fmt.Errorf("writing todo file: %w", err)
	}

	return nil
}

// Add 添加新任务
func (tl *TodoList) Add(title string) (*Task, error) {
	if strings.TrimSpace(title) == "" {
		return nil, fmt.Errorf("task title cannot be empty")
	}

	task := Task{
		ID:        tl.NextID,
		Title:     strings.TrimSpace(title),
		Done:      false,
		CreatedAt: time.Now(),
	}

	tl.Tasks = append(tl.Tasks, task)
	tl.NextID++

	if err := tl.save(); err != nil {
		return nil, fmt.Errorf("saving after add: %w", err)
	}

	return &task, nil
}

// List 列出所有任务
func (tl *TodoList) List(filter string) {
	if len(tl.Tasks) == 0 {
		fmt.Println(colorYellow + "  📋 没有任务。使用 'add' 命令添加新任务。" + colorReset)
		return
	}

	total, done, pending := 0, 0, 0
	for _, t := range tl.Tasks {
		if t.Done {
			done++
		} else {
			pending++
		}
		total++
	}

	fmt.Printf("\n%s📋 TODO List%s  (%s%d 待办%s | %s%d 完成%s | %d 总计)\n\n",
		colorBold, colorReset,
		colorYellow, pending, colorReset,
		colorGreen, done, colorReset,
		total)

	for _, t := range tl.Tasks {
		switch filter {
		case "done":
			if t.Done {
				fmt.Println(t.String())
			}
		case "pending":
			if !t.Done {
				fmt.Println(t.String())
			}
		default:
			fmt.Println(t.String())
		}
	}
	fmt.Println()
}

// Done 标记任务为完成
func (tl *TodoList) Done(id int) error {
	for i := range tl.Tasks {
		if tl.Tasks[i].ID == id {
			if tl.Tasks[i].Done {
				return fmt.Errorf("task %d is already done", id)
			}
			now := time.Now()
			tl.Tasks[i].Done = true
			tl.Tasks[i].CompletedAt = &now
			return tl.save()
		}
	}
	return fmt.Errorf("task %d not found", id)
}

// Delete 删除任务
func (tl *TodoList) Delete(id int) error {
	for i, t := range tl.Tasks {
		if t.ID == id {
			tl.Tasks = append(tl.Tasks[:i], tl.Tasks[i+1:]...)
			return tl.save()
		}
	}
	return fmt.Errorf("task %d not found", id)
}

// ============================================================
// 帮助信息
// ============================================================

func printUsage() {
	fmt.Printf(`
%sCLI TODO 管理器%s — Go 语言 Phase 1 项目

%s用法:%s
  todo add <title>         添加新任务
  todo list [all|done|pending]   列出任务
  todo done <id>           标记任务完成
  todo delete <id>         删除任务
  todo help                显示帮助

%s示例:%s
  todo add "学习 Go 并发编程"
  todo list
  todo done 1
  todo delete 2

`, colorBold, colorReset, colorBlue, colorReset, colorBlue, colorReset)
}

// ============================================================
// main
// ============================================================

func main() {
	// 数据文件路径
	todoFile := ".todo.json"

	tl, err := NewTodoList(todoFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s错误: %v%s\n", colorRed, err, colorReset)
		os.Exit(1)
	}

	if len(os.Args) < 2 {
		printUsage()
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "%s错误: 请提供任务标题%s\n", colorRed, colorReset)
			fmt.Println("用法: todo add <title>")
			os.Exit(1)
		}
		title := strings.Join(os.Args[2:], " ")
		task, err := tl.Add(title)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s错误: %v%s\n", colorRed, err, colorReset)
			os.Exit(1)
		}
		fmt.Printf("%s✅ 已添加任务 #%d: %s%s\n", colorGreen, task.ID, task.Title, colorReset)

	case "list", "ls":
		filter := "all"
		if len(os.Args) >= 3 {
			filter = os.Args[2]
		}
		tl.List(filter)

	case "done", "complete":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "%s错误: 请提供任务 ID%s\n", colorRed, colorReset)
			os.Exit(1)
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s错误: 无效的任务 ID: %s%s\n", colorRed, os.Args[2], colorReset)
			os.Exit(1)
		}
		if err := tl.Done(id); err != nil {
			fmt.Fprintf(os.Stderr, "%s错误: %v%s\n", colorRed, err, colorReset)
			os.Exit(1)
		}
		fmt.Printf("%s✅ 任务 #%d 已完成!%s\n", colorGreen, id, colorReset)

	case "delete", "rm":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "%s错误: 请提供任务 ID%s\n", colorRed, colorReset)
			os.Exit(1)
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s错误: 无效的任务 ID: %s%s\n", colorRed, os.Args[2], colorReset)
			os.Exit(1)
		}
		if err := tl.Delete(id); err != nil {
			fmt.Fprintf(os.Stderr, "%s错误: %v%s\n", colorRed, err, colorReset)
			os.Exit(1)
		}
		fmt.Printf("%s🗑️  任务 #%d 已删除%s\n", colorYellow, id, colorReset)

	case "help", "-h", "--help":
		printUsage()

	default:
		fmt.Fprintf(os.Stderr, "%s错误: 未知命令 '%s'%s\n", colorRed, command, colorReset)
		printUsage()
		os.Exit(1)
	}
}
