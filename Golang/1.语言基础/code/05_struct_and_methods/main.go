// Package main 演示 Struct 与方法的核心概念
package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// ============================================================
// 练习1：图形系统 — 接口与多态
// ============================================================

// Shape 图形接口
type Shape interface {
	Area() float64
	Perimeter() float64
	String() string
}

// Circle 圆形
type Circle struct {
	Radius float64
}

func NewCircle(radius float64) *Circle {
	return &Circle{Radius: radius}
}

func (c *Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c *Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func (c *Circle) String() string {
	return fmt.Sprintf("Circle(r=%.2f)", c.Radius)
}

// Rectangle 矩形
type Rectangle struct {
	Width, Height float64
}

func NewRectangle(w, h float64) *Rectangle {
	return &Rectangle{Width: w, Height: h}
}

func (r *Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r *Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (r *Rectangle) String() string {
	return fmt.Sprintf("Rectangle(%.2f×%.2f)", r.Width, r.Height)
}

// Triangle 三角形
type Triangle struct {
	A, B, C float64 // 三条边长
}

func NewTriangle(a, b, c float64) (*Triangle, error) {
	// 三角形不等式验证
	if a+b <= c || a+c <= b || b+c <= a {
		return nil, fmt.Errorf("invalid triangle sides: %.2f, %.2f, %.2f", a, b, c)
	}
	return &Triangle{A: a, B: b, C: c}, nil
}

func (t *Triangle) Area() float64 {
	// 海伦公式
	s := t.Perimeter() / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

func (t *Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

func (t *Triangle) String() string {
	return fmt.Sprintf("Triangle(%.2f, %.2f, %.2f)", t.A, t.B, t.C)
}

// PrintShapeInfo 接受 Shape 接口，打印图形信息
func PrintShapeInfo(s Shape) {
	fmt.Printf("  %s\n", s)
	fmt.Printf("    面积:   %.4f\n", s.Area())
	fmt.Printf("    周长:   %.4f\n", s.Perimeter())
}

func demoShapeSystem() {
	fmt.Println("=== 图形系统 ===")

	shapes := []Shape{
		NewCircle(5),
		NewRectangle(3, 4),
	}

	tri, err := NewTriangle(3, 4, 5)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		shapes = append(shapes, tri)
	}

	for _, s := range shapes {
		PrintShapeInfo(s)
	}

	// 总面积
	totalArea := 0.0
	for _, s := range shapes {
		totalArea += s.Area()
	}
	fmt.Printf("  总面积: %.4f\n", totalArea)
}

// ============================================================
// 练习2：日志系统 — 组合与装饰器
// ============================================================

// Logger 基础日志器
type Logger struct {
	output    *strings.Builder
	prefix    string
	showTime  bool
	level     string
}

// LogOption 日志器选项
type LogOption func(*Logger)

func WithPrefix(prefix string) LogOption {
	return func(l *Logger) { l.prefix = prefix }
}

func WithTimestamp(enable bool) LogOption {
	return func(l *Logger) { l.showTime = enable }
}

func WithLevel(level string) LogOption {
	return func(l *Logger) { l.level = level }
}

func NewLogger(opts ...LogOption) *Logger {
	l := &Logger{
		output: &strings.Builder{},
		level:  "INFO",
	}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

func (l *Logger) Log(msg string) {
	var parts []string

	if l.showTime {
		parts = append(parts, time.Now().Format("15:04:05"))
	}
	if l.level != "" {
		parts = append(parts, fmt.Sprintf("[%s]", l.level))
	}
	if l.prefix != "" {
		parts = append(parts, fmt.Sprintf("<%s>", l.prefix))
	}
	parts = append(parts, msg)

	line := strings.Join(parts, " ")
	l.output.WriteString(line + "\n")
	fmt.Println(line)
}

func (l *Logger) GetOutput() string {
	return l.output.String()
}

func demoLoggerSystem() {
	fmt.Println("\n=== 日志系统 ===")

	// 简单日志
	simple := NewLogger()
	simple.Log("简单日志消息")

	// 带前缀和时间戳的日志
	detailed := NewLogger(
		WithPrefix("HTTP"),
		WithTimestamp(true),
		WithLevel("DEBUG"),
	)
	detailed.Log("收到请求 GET /api/users")
	detailed.Log("查询数据库...")
	detailed.Log("返回 200 OK")
}

// ============================================================
// 练习3：链式 HTTP Request Builder
// ============================================================

// HTTPRequest 构建器
type HTTPRequest struct {
	method  string
	url     string
	headers map[string]string
	body    string
	timeout time.Duration
	queries map[string]string
}

func NewRequest(url string) *HTTPRequest {
	return &HTTPRequest{
		method:  "GET",
		url:     url,
		headers: make(map[string]string),
		timeout: 30 * time.Second,
		queries: make(map[string]string),
	}
}

func (r *HTTPRequest) Method(method string) *HTTPRequest {
	r.method = method
	return r
}

func (r *HTTPRequest) Header(key, value string) *HTTPRequest {
	r.headers[key] = value
	return r
}

func (r *HTTPRequest) Body(body string) *HTTPRequest {
	r.body = body
	return r
}

func (r *HTTPRequest) Timeout(d time.Duration) *HTTPRequest {
	r.timeout = d
	return r
}

func (r *HTTPRequest) Query(key, value string) *HTTPRequest {
	r.queries[key] = value
	return r
}

// Describe 描述请求（不真正发送）
func (r *HTTPRequest) Describe() string {
	var sb strings.Builder

	// URL + Query
	url := r.url
	if len(r.queries) > 0 {
		params := make([]string, 0, len(r.queries))
		for k, v := range r.queries {
			params = append(params, fmt.Sprintf("%s=%s", k, v))
		}
		url += "?" + strings.Join(params, "&")
	}

	sb.WriteString(fmt.Sprintf("%s %s\n", r.method, url))
	sb.WriteString(fmt.Sprintf("Timeout: %v\n", r.timeout))

	for k, v := range r.headers {
		sb.WriteString(fmt.Sprintf("Header: %s: %s\n", k, v))
	}

	if r.body != "" {
		sb.WriteString(fmt.Sprintf("Body: %s\n", r.body))
	}

	return sb.String()
}

func demoRequestBuilder() {
	fmt.Println("\n=== HTTP Request Builder ===")

	// GET 请求
	getReq := NewRequest("https://api.example.com/users").
		Header("Accept", "application/json").
		Header("Authorization", "Bearer token123").
		Query("page", "1").
		Query("limit", "10").
		Timeout(5 * time.Second)
	fmt.Println(getReq.Describe())

	// POST 请求
	postReq := NewRequest("https://api.example.com/users").
		Method("POST").
		Header("Content-Type", "application/json").
		Body(`{"name": "Alice", "email": "alice@example.com"}`).
		Timeout(10 * time.Second)
	fmt.Println(postReq.Describe())
}

// ============================================================
// 额外：嵌入与组合演示
// ============================================================

// Base 基础类型
type Base struct {
	ID        int
	CreatedAt time.Time
}

func (b Base) Created() string {
	return b.CreatedAt.Format("2006-01-02 15:04:05")
}

// User 嵌入 Base
type User struct {
	Base
	Name  string
	Email string
}

// Article 嵌入 Base
type Article struct {
	Base
	Title   string
	Content string
	Author  *User
}

func demoEmbedding() {
	fmt.Println("=== 嵌入与组合 ===")

	user := &User{
		Base:  Base{ID: 1, CreatedAt: time.Now()},
		Name:  "Alice",
		Email: "alice@example.com",
	}

	article := &Article{
		Base:    Base{ID: 100, CreatedAt: time.Now()},
		Title:   "Go Embedding vs Inheritance",
		Content: "Go prefers composition over inheritance...",
		Author:  user,
	}

	// 嵌入类型的字段和方法被提升
	fmt.Printf("User: ID=%d, Name=%s, Created=%s\n",
		user.ID, user.Name, user.Created())
	fmt.Printf("Article: ID=%d, Title=%s, Author=%s\n",
		article.ID, article.Title, article.Author.Name)
}

// ============================================================
// main
// ============================================================

func main() {
	demoShapeSystem()
	demoLoggerSystem()
	demoRequestBuilder()
	demoEmbedding()
}
