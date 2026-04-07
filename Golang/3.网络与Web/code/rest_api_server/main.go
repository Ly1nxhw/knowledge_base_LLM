// 手写 RESTful API 服务 — 不使用任何框架，纯 net/http
//
// 功能: User CRUD API + 中间件链 + JSON 响应
// 路由:
//   GET    /api/v1/users          → 列表（支持分页和搜索）
//   GET    /api/v1/users/{id}     → 详情
//   POST   /api/v1/users          → 创建
//   PUT    /api/v1/users/{id}     → 更新
//   DELETE /api/v1/users/{id}     → 删除
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ============================================================
// 数据模型
// ============================================================

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Age       int       `json:"age,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age,omitempty"`
}

func (r *CreateUserRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if !strings.Contains(r.Email, "@") {
		return fmt.Errorf("invalid email format")
	}
	return nil
}

// ============================================================
// 内存存储
// ============================================================

type UserStore struct {
	mu     sync.RWMutex
	users  map[int]User
	nextID int
}

func NewUserStore() *UserStore {
	store := &UserStore{
		users:  make(map[int]User),
		nextID: 1,
	}
	// 预填充数据
	store.Create(CreateUserRequest{Name: "Alice", Email: "alice@example.com", Age: 28})
	store.Create(CreateUserRequest{Name: "Bob", Email: "bob@example.com", Age: 35})
	store.Create(CreateUserRequest{Name: "Charlie", Email: "charlie@example.com", Age: 22})
	return store
}

func (s *UserStore) GetAll(search string, page, pageSize int) ([]User, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var filtered []User
	for _, u := range s.users {
		if search == "" || strings.Contains(strings.ToLower(u.Name), strings.ToLower(search)) ||
			strings.Contains(strings.ToLower(u.Email), strings.ToLower(search)) {
			filtered = append(filtered, u)
		}
	}

	total := len(filtered)
	start := (page - 1) * pageSize
	if start >= total {
		return []User{}, total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return filtered[start:end], total
}

func (s *UserStore) GetByID(id int) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[id]
	return user, ok
}

func (s *UserStore) Create(req CreateUserRequest) User {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	user := User{
		ID:        s.nextID,
		Name:      req.Name,
		Email:     req.Email,
		Age:       req.Age,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.users[s.nextID] = user
	s.nextID++
	return user
}

func (s *UserStore) Update(id int, req CreateUserRequest) (User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, ok := s.users[id]
	if !ok {
		return User{}, false
	}
	user.Name = req.Name
	user.Email = req.Email
	user.Age = req.Age
	user.UpdatedAt = time.Now()
	s.users[id] = user
	return user, true
}

func (s *UserStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.users[id]
	if ok {
		delete(s.users, id)
	}
	return ok
}

// ============================================================
// 统一响应格式
// ============================================================

type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type Meta struct {
	Page      int `json:"page"`
	PageSize  int `json:"page_size"`
	Total     int `json:"total"`
	TotalPage int `json:"total_page"`
}

func writeJSON(w http.ResponseWriter, status int, resp APIResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}

// ============================================================
// 中间件
// ============================================================

type Middleware func(http.Handler) http.Handler

// Logger 日志中间件
func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := &statusResponseWriter{ResponseWriter: w, statusCode: 200}
		next.ServeHTTP(wrapped, r)
		log.Printf("%-7s %-30s %d %v", r.Method, r.URL.String(), wrapped.statusCode, time.Since(start))
	})
}

type statusResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusResponseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

// CORS 跨域中间件
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Recovery panic 恢复中间件
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("PANIC: %v", err)
				writeJSON(w, http.StatusInternalServerError, APIResponse{
					Code:    500,
					Message: "internal server error",
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Chain 中间件链
func Chain(handler http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

// ============================================================
// Handler
// ============================================================

type UserHandler struct {
	store *UserStore
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	// 解析查询参数
	query := r.URL.Query()
	search := query.Get("q")
	page, _ := strconv.Atoi(query.Get("page"))
	if page <= 0 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(query.Get("page_size"))
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	users, total := h.store.GetAll(search, page, pageSize)

	writeJSON(w, http.StatusOK, APIResponse{
		Code:    200,
		Message: "success",
		Data:    users,
		Meta: &Meta{
			Page:      page,
			PageSize:  pageSize,
			Total:     total,
			TotalPage: (total + pageSize - 1) / pageSize,
		},
	})
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Code:    400,
			Message: "invalid user ID",
			Error:   err.Error(),
		})
		return
	}

	user, ok := h.store.GetByID(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, APIResponse{
			Code:    404,
			Message: fmt.Sprintf("user %d not found", id),
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Code:    200,
		Message: "success",
		Data:    user,
	})
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Code:    400,
			Message: "invalid request body",
			Error:   err.Error(),
		})
		return
	}

	if err := req.Validate(); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, APIResponse{
			Code:    422,
			Message: "validation failed",
			Error:   err.Error(),
		})
		return
	}

	user := h.store.Create(req)
	writeJSON(w, http.StatusCreated, APIResponse{
		Code:    201,
		Message: "user created",
		Data:    user,
	})
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Code:    400,
			Message: "invalid user ID",
			Error:   err.Error(),
		})
		return
	}

	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Code:    400,
			Message: "invalid request body",
			Error:   err.Error(),
		})
		return
	}

	if err := req.Validate(); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, APIResponse{
			Code:    422,
			Message: "validation failed",
			Error:   err.Error(),
		})
		return
	}

	user, ok := h.store.Update(id, req)
	if !ok {
		writeJSON(w, http.StatusNotFound, APIResponse{
			Code:    404,
			Message: fmt.Sprintf("user %d not found", id),
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Code:    200,
		Message: "user updated",
		Data:    user,
	})
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Code:    400,
			Message: "invalid user ID",
			Error:   err.Error(),
		})
		return
	}

	if !h.store.Delete(id) {
		writeJSON(w, http.StatusNotFound, APIResponse{
			Code:    404,
			Message: fmt.Sprintf("user %d not found", id),
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Code:    200,
		Message: fmt.Sprintf("user %d deleted", id),
	})
}

// ============================================================
// main
// ============================================================

func main() {
	store := NewUserStore()
	userHandler := &UserHandler{store: store}

	mux := http.NewServeMux()

	// Go 1.22+ 增强路由
	mux.HandleFunc("GET /api/v1/users", userHandler.List)
	mux.HandleFunc("GET /api/v1/users/{id}", userHandler.GetByID)
	mux.HandleFunc("POST /api/v1/users", userHandler.Create)
	mux.HandleFunc("PUT /api/v1/users/{id}", userHandler.Update)
	mux.HandleFunc("DELETE /api/v1/users/{id}", userHandler.Delete)

	// 健康检查
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, APIResponse{Code: 200, Message: "ok"})
	})

	// 应用中间件链
	handler := Chain(mux, RecoveryMiddleware, LoggerMiddleware, CORSMiddleware)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	fmt.Println("🚀 RESTful API Server starting on http://localhost:8080")
	fmt.Println("   GET    /api/v1/users")
	fmt.Println("   GET    /api/v1/users/{id}")
	fmt.Println("   POST   /api/v1/users")
	fmt.Println("   PUT    /api/v1/users/{id}")
	fmt.Println("   DELETE /api/v1/users/{id}")
	fmt.Println("   GET    /health")
	fmt.Println()

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
