// Package main 演示 Go 错误处理的核心概念与最佳实践
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// ============================================================
// 练习1：多层错误包装与处理
// ============================================================

// AppConfig 应用配置
type AppConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	LogLevel string `json:"log_level"`
}

// readFile 模拟读取文件
func readFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file %s: %w", path, err)
	}
	return data, nil
}

// parseJSON 解析 JSON 配置
func parseJSON(data []byte) (*AppConfig, error) {
	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing JSON: %w", err)
	}
	return &cfg, nil
}

// validateConfig 验证配置有效性
func validateConfig(cfg *AppConfig) error {
	var errs []error

	if cfg.Host == "" {
		errs = append(errs, errors.New("host is required"))
	}
	if cfg.Port <= 0 || cfg.Port > 65535 {
		errs = append(errs, fmt.Errorf("invalid port: %d", cfg.Port))
	}
	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[strings.ToLower(cfg.LogLevel)] {
		errs = append(errs, fmt.Errorf("invalid log level: %q", cfg.LogLevel))
	}

	return errors.Join(errs...)
}

// LoadConfig 完整的配置加载函数（展示错误链）
func LoadConfig(path string) (*AppConfig, error) {
	data, err := readFile(path)
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}

	cfg, err := parseJSON(data)
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}

	if err := validateConfig(cfg); err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}

	return cfg, nil
}

func demoErrorChain() {
	fmt.Println("=== 错误链演示 ===")

	// 尝试加载不存在的文件
	_, err := LoadConfig("nonexistent.json")
	if err != nil {
		fmt.Printf("错误: %v\n", err)

		// 使用 errors.Is 检查错误链
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("→ 诊断: 配置文件不存在")
		}

		// 使用 errors.As 提取特定类型
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			fmt.Printf("→ 操作: %s, 路径: %s\n", pathErr.Op, pathErr.Path)
		}
	}

	// 尝试解析无效 JSON
	fmt.Println()
	tmpFile := writeTempFile([]byte(`{"host": "", "port": -1, "log_level": "invalid"}`))
	defer os.Remove(tmpFile)

	_, err = LoadConfig(tmpFile)
	if err != nil {
		fmt.Printf("验证错误: %v\n", err)
	}
}

// writeTempFile 创建临时文件并返回路径
func writeTempFile(data []byte) string {
	f, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		panic(err)
	}
	f.Write(data)
	f.Close()
	return f.Name()
}

// ============================================================
// 练习2：Retry 函数
// ============================================================

// Retry 尝试执行函数，失败时重试
func Retry(attempts int, delay time.Duration, fn func() error) error {
	var errs []error

	for i := 0; i < attempts; i++ {
		err := fn()
		if err == nil {
			return nil
		}

		errs = append(errs, fmt.Errorf("attempt %d: %w", i+1, err))
		fmt.Printf("  重试 %d/%d: %v\n", i+1, attempts, err)

		if i < attempts-1 {
			time.Sleep(delay)
		}
	}

	return fmt.Errorf("all %d attempts failed: %w", attempts, errors.Join(errs...))
}

func demoRetry() {
	fmt.Println("\n=== Retry 函数演示 ===")

	callCount := 0
	// 模拟前 2 次失败，第 3 次成功的函数
	unreliable := func() error {
		callCount++
		if callCount < 3 {
			return fmt.Errorf("connection refused (attempt %d)", callCount)
		}
		fmt.Println("  → 连接成功!")
		return nil
	}

	err := Retry(5, 100*time.Millisecond, unreliable)
	if err != nil {
		fmt.Printf("最终失败: %v\n", err)
	} else {
		fmt.Println("最终成功!")
	}

	// 演示全部失败的情况
	fmt.Println()
	alwaysFail := func() error {
		return errors.New("service unavailable")
	}
	err = Retry(3, 50*time.Millisecond, alwaysFail)
	if err != nil {
		fmt.Printf("全部失败: %v\n", err)
	}
}

// ============================================================
// 练习3：自定义 HTTPError
// ============================================================

// HTTPError 自定义 HTTP 错误类型
type HTTPError struct {
	StatusCode int
	Message    string
	Cause      error
}

func (e *HTTPError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("HTTP %d: %s (caused by: %v)", e.StatusCode, e.Message, e.Cause)
	}
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
}

// Unwrap 让 errors.Is/errors.As 能遍历错误链
func (e *HTTPError) Unwrap() error {
	return e.Cause
}

// 预定义的哨兵错误
var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrNotFound     = errors.New("not found")
)

// NewHTTPError 创建 HTTP 错误
func NewHTTPError(code int, msg string, cause error) *HTTPError {
	return &HTTPError{
		StatusCode: code,
		Message:    msg,
		Cause:      cause,
	}
}

// simulateAPICall 模拟 API 调用
func simulateAPICall(token string) (*AppConfig, error) {
	if token == "" {
		return nil, NewHTTPError(401, "missing auth token", ErrUnauthorized)
	}
	if token == "expired" {
		return nil, NewHTTPError(403, "token expired", ErrForbidden)
	}
	if token == "notfound" {
		return nil, NewHTTPError(404, "resource not found", ErrNotFound)
	}
	return &AppConfig{Host: "localhost", Port: 8080, LogLevel: "info"}, nil
}

func demoHTTPError() {
	fmt.Println("\n=== 自定义 HTTPError 演示 ===")

	testCases := []struct {
		name  string
		token string
	}{
		{"空 token", ""},
		{"过期 token", "expired"},
		{"资源不存在", "notfound"},
		{"正常请求", "valid-token"},
	}

	for _, tc := range testCases {
		fmt.Printf("\n--- %s ---\n", tc.name)
		cfg, err := simulateAPICall(tc.token)
		if err != nil {
			fmt.Printf("错误: %v\n", err)

			// errors.Is 沿错误链查找
			if errors.Is(err, ErrUnauthorized) {
				fmt.Println("→ 处理: 请登录")
			} else if errors.Is(err, ErrForbidden) {
				fmt.Println("→ 处理: 请刷新 token")
			} else if errors.Is(err, ErrNotFound) {
				fmt.Println("→ 处理: 检查资源路径")
			}

			// errors.As 提取 HTTPError
			var httpErr *HTTPError
			if errors.As(err, &httpErr) {
				fmt.Printf("→ 状态码: %d\n", httpErr.StatusCode)
			}
		} else {
			fmt.Printf("成功: %+v\n", cfg)
		}
	}
}

// ============================================================
// 额外：errWriter 模式
// ============================================================

type errWriter struct {
	w   *strings.Builder
	err error
}

func (ew *errWriter) write(s string) {
	if ew.err != nil {
		return
	}
	_, ew.err = ew.w.WriteString(s)
}

func demoErrWriter() {
	fmt.Println("\n=== errWriter 模式 ===")

	var sb strings.Builder
	ew := &errWriter{w: &sb}

	// 多次写入，只需检查一次错误
	ew.write("<!DOCTYPE html>\n")
	ew.write("<html>\n")
	ew.write("<head><title>Hello</title></head>\n")
	ew.write("<body>\n")
	ew.write("  <h1>Hello, World!</h1>\n")
	ew.write("</body>\n")
	ew.write("</html>\n")

	if ew.err != nil {
		fmt.Printf("写入失败: %v\n", ew.err)
	} else {
		fmt.Printf("写入成功 (%d bytes):\n%s", sb.Len(), sb.String())
	}
}

// ============================================================
// main
// ============================================================

func main() {
	demoErrorChain()
	demoRetry()
	demoHTTPError()
	demoErrWriter()
}
