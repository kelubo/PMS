// Package api 对前端提供 HTTP JSON API。前端静态文件由 Nginx 托管，/pms/api 反向代理到本服务。
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"pms/internal/auth"
	"pms/internal/config"
	"pms/internal/store"
)

// Server HTTP API 服务。
type Server struct {
	http     *http.Server
	store    *store.Store
	auth     *auth.Manager
	provider string
}

// Start 启动 API 服务（非阻塞，返回后可 defer Stop）。
func Start(cfg *config.Config, st *store.Store, mgr *auth.Manager) (*Server, error) {
	ln, err := net.Listen("tcp", cfg.Server.Listen)
	if err != nil {
		return nil, fmt.Errorf("监听 %s 失败: %w", cfg.Server.Listen, err)
	}
	s := &Server{store: st, auth: mgr, provider: mgr.ProviderName()}
	s.http = &http.Server{Handler: s.routes(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		log.Printf("PMS API 监听 %s（认证后端: %s）", cfg.Server.Listen, s.provider)
		if err := s.http.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP 服务异常退出: %v", err)
		}
	}()
	return s, nil
}

// Stop 停止服务。
func (s *Server) Stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.http.Shutdown(ctx)
}

const apiBase = "/pms/api/v1/"

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(apiBase+"health", s.handleHealth)
	mux.HandleFunc(apiBase+"auth/status", s.handleAuthStatus)
	mux.HandleFunc(apiBase+"auth/login", s.handleLogin)

	guard := s.requireAuth
	mux.Handle(apiBase+"auth/logout", guard(http.HandlerFunc(s.handleLogout)))
	mux.Handle(apiBase+"auth/me", guard(http.HandlerFunc(s.handleMe)))
	mux.Handle(apiBase+"dashboard", guard(http.HandlerFunc(s.handleDashboard)))
	mux.Handle(apiBase+"projects", guard(http.HandlerFunc(s.handleProjects)))
	mux.Handle(apiBase+"projects/", guard(http.HandlerFunc(s.handleProjects)))
	mux.Handle(apiBase+"fields", guard(http.HandlerFunc(s.handleFields)))
	return mux
}

// authContextKey 登录用户名在请求上下文中的键。
type authContextKey struct{}

// requireAuth 校验 Bearer 令牌。未启用认证时放行。
func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.auth.Enabled() {
			next.ServeHTTP(w, r)
			return
		}
		username, _, ok := s.auth.Validate(bearerToken(r))
		if !ok {
			w.Header().Set("WWW-Authenticate", `Bearer realm="pms"`)
			writeError(w, http.StatusUnauthorized, "未登录或登录已过期")
			return
		}
		ctx := context.WithValue(r.Context(), authContextKey{}, username)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func bearerToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	const prefix = "bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(header[len(prefix):])
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "time": time.Now()})
}

type authStatusResponse struct {
	Enabled       bool   `json:"enabled"`
	Provider      string `json:"provider"`
	UserCount     int    `json:"user_count"`
	Authenticated bool   `json:"authenticated"`
	Username      string `json:"username,omitempty"`
}

func (s *Server) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	resp := authStatusResponse{
		Enabled: s.auth.Enabled(), Provider: s.provider, UserCount: s.auth.UserCount(),
	}
	if username, _, ok := s.auth.Validate(bearerToken(r)); ok {
		resp.Authenticated = true
		resp.Username = username
	}
	writeJSON(w, http.StatusOK, resp)
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type loginResponse struct {
	Username  string    `json:"username"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	ok, err := s.auth.Authenticate(strings.TrimSpace(req.Username), req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		writeError(w, http.StatusUnauthorized, "账号或密码错误")
		return
	}
	token, expiresAt, err := s.auth.StartSession(req.Username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "创建会话失败")
		return
	}
	writeJSON(w, http.StatusOK, loginResponse{Username: req.Username, Token: token, ExpiresAt: expiresAt})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	s.auth.Logout(bearerToken(r))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	username, _ := r.Context().Value(authContextKey{}).(string)
	writeJSON(w, http.StatusOK, map[string]any{"username": username})
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	data, err := s.store.Dashboard()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, data)
}

// handleFields 返回列定义，供前端动态生成表单/搜索项，避免字段漏配。
func (s *Server) handleFields(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, store.Columns)
}

// handleProjects 分发 /projects[/{id}]。
func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, apiBase), "/")
	parts := []string{}
	if rest != "" {
		parts = strings.Split(rest, "/")
	}
	if len(parts) == 0 || len(parts) > 2 || parts[0] != "projects" {
		writeError(w, http.StatusNotFound, "未知路径")
		return
	}
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			s.listProjects(w, r)
		case http.MethodPost:
			s.createProject(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "不支持的方法")
		}
		return
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "非法 ID")
		return
	}
	switch r.Method {
	case http.MethodGet:
		p, err := s.store.Get(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if p == nil {
			writeError(w, http.StatusNotFound, "项目不存在")
			return
		}
		writeJSON(w, http.StatusOK, p)
	case http.MethodPut:
		s.updateProject(w, r, id)
	case http.MethodDelete:
		if err := s.store.Delete(id); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		writeError(w, http.StatusMethodNotAllowed, "不支持的方法")
	}
}

func (s *Server) listProjects(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	filter := map[string]string{}
	for key := range q {
		if store.KnownField(key) {
			filter[key] = q.Get(key)
		}
	}
	query := store.ListQuery{Q: q.Get("q"), Filter: filter, Limit: limit, Offset: offset}
	items, err := s.store.List(query)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	total, err := s.store.Count(query)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
	body, err := decodeMap(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := s.store.Create(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) updateProject(w http.ResponseWriter, r *http.Request, id int64) {
	body, err := decodeMap(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.Update(id, body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func allowMethod(w http.ResponseWriter, r *http.Request, want string) bool {
	if r.Method == want {
		return true
	}
	writeError(w, http.StatusMethodNotAllowed, "不支持的方法")
	return false
}

func decodeJSON(r *http.Request, dst any) error {
	return json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(dst)
}

func decodeMap(r *http.Request) (map[string]any, error) {
	var body map[string]any
	if err := decodeJSON(r, &body); err != nil {
		return nil, fmt.Errorf("请求格式错误")
	}
	if body == nil {
		return nil, fmt.Errorf("请求体不能为空")
	}
	return body, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"error": message})
}
