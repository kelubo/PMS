// Package store 负责 PMS 数据库连接与 projects 表的数据访问。
package store

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"pms/internal/config"
)

// Store 持有数据库连接池。
type Store struct {
	DB *sql.DB
}

// Open 建立连接池并做一次 Ping 验证。
func Open(cfg config.MySQLConfig) (*Store, error) {
	if cfg.DSN == "" {
		return nil, fmt.Errorf("mysql.dsn 未配置")
	}
	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Minute)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	return &Store{DB: db}, nil
}

// Close 关闭连接池。
func (s *Store) Close() error { return s.DB.Close() }

// Column 定义一个可写列的元信息。
type Column struct {
	Name   string // 数据库列名
	JSON   string // 前端字段名（驼峰）
	Search bool   // 是否参与模糊搜索
	Filter bool   // 是否支持等值过滤
}

// Columns 是 projects 表的全部业务列。顺序即 SELECT / VALUES 顺序，务必与扫描一致。
// id / created_at / updated_at 不在此列：id 由迁移保留，两个时间戳由数据库维护。
var Columns = []Column{
	{Name: "project_name", JSON: "projectName", Search: true, Filter: true},
	{Name: "project_name_en", JSON: "projectNameEn", Search: true},
	{Name: "repository_url", JSON: "repositoryUrl", Search: true},
	{Name: "sub_project_name", JSON: "subProjectName", Search: true},
	{Name: "sub_project_name_en", JSON: "subProjectNameEn", Search: true},
	{Name: "responsible_person", JSON: "responsiblePerson", Search: true, Filter: true},
	{Name: "project_status", JSON: "projectStatus", Search: true, Filter: true},
	{Name: "test_environment_device_type", JSON: "testEnvironmentDeviceType", Search: true},
	{Name: "test_environment_validity_date", JSON: "testEnvironmentValidityDate"},
	{Name: "test_environment_ip_public", JSON: "testEnvironmentIpPublic", Search: true},
	{Name: "test_environment_port_nat", JSON: "testEnvironmentPortNat"},
	{Name: "test_environment_ip_host", JSON: "testEnvironmentIpHost", Search: true},
	{Name: "test_environment_port_host", JSON: "testEnvironmentPortHost"},
	{Name: "test_environment_ip_virtual", JSON: "testEnvironmentIpVirtual", Search: true},
	{Name: "test_environment_port_virtual", JSON: "testEnvironmentPortVirtual"},
	{Name: "test_environment_name_container", JSON: "testEnvironmentNameContainer", Search: true},
	{Name: "test_environment_port_container", JSON: "testEnvironmentPortContainer"},
	{Name: "production_device_type", JSON: "productionDeviceType", Search: true},
	{Name: "production_validity_date", JSON: "productionValidityDate"},
	{Name: "production_ip_public", JSON: "productionIpPublic", Search: true},
	{Name: "production_ip_host", JSON: "productionIpHost", Search: true},
	{Name: "production_port_host", JSON: "productionPortHost"},
	{Name: "production_ip_virtual", JSON: "productionIpVirtual", Search: true},
	{Name: "production_port_virtual", JSON: "productionPortVirtual"},
	{Name: "production_port_container", JSON: "productionPortContainer"},
	{Name: "production_domain", JSON: "productionDomain", Search: true},
}

var jsonToColumn = func() map[string]Column {
	m := make(map[string]Column, len(Columns))
	for _, c := range Columns {
		m[c.JSON] = c
	}
	return m
}()

// Project 用 map 承载，键为前端 JSON 字段名（驼峰）。
type Project map[string]any

// selectColumns 完整的 SELECT 列清单。
var selectColumns = func() string {
	parts := []string{"id"}
	for _, c := range Columns {
		parts = append(parts, c.Name)
	}
	parts = append(parts, "created_at", "updated_at")
	return strings.Join(parts, ", ")
}()

// scanRow 把一行扫描成 Project，值为 nil 的列输出 nil（前端得到 null）。
func scanRow(rows *sql.Rows) (Project, error) {
	count := len(Columns) + 3
	raw := make([]any, count)
	ptrs := make([]any, count)
	for i := range raw {
		ptrs[i] = &raw[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return nil, err
	}
	out := Project{"id": raw[0]}
	for i, c := range Columns {
		out[c.JSON] = normalize(raw[i+1])
	}
	out["created_at"] = normalize(raw[count-2])
	out["updated_at"] = normalize(raw[count-1])
	return out, nil
}

// normalize 把 []byte / time.Time 转成 JSON 友好的值。
func normalize(v any) any {
	switch x := v.(type) {
	case []byte:
		return string(x)
	case time.Time:
		return x.Format("2006-01-02 15:04:05")
	default:
		return v
	}
}

// ListQuery 列表查询条件。
type ListQuery struct {
	Q      string
	Filter map[string]string // 键为 JSON 字段名
	Limit  int
	Offset int
}

func buildWhere(q ListQuery) (string, []any) {
	clauses := []string{"1=1"}
	args := []any{}
	if keyword := strings.TrimSpace(q.Q); keyword != "" {
		likes := []string{}
		for _, c := range Columns {
			if c.Search {
				likes = append(likes, c.Name+" LIKE ?")
				args = append(args, "%"+keyword+"%")
			}
		}
		if len(likes) > 0 {
			clauses = append(clauses, "("+strings.Join(likes, " OR ")+")")
		}
	}
	for _, c := range Columns {
		if !c.Filter {
			continue
		}
		if v := strings.TrimSpace(q.Filter[c.JSON]); v != "" {
			clauses = append(clauses, c.Name+" = ?")
			args = append(args, v)
		}
	}
	return strings.Join(clauses, " AND "), args
}

// List 分页查询项目列表，始终返回空数组而非 null。
func (s *Store) List(q ListQuery) ([]Project, error) {
	where, args := buildWhere(q)
	limit := q.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	query := fmt.Sprintf("SELECT %s FROM projects WHERE %s ORDER BY id DESC LIMIT ? OFFSET ?", selectColumns, where)
	args = append(args, limit, q.Offset)
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Project{}
	for rows.Next() {
		p, err := scanRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Count 统计符合条件的记录数。
func (s *Store) Count(q ListQuery) (int, error) {
	where, args := buildWhere(q)
	var n int
	err := s.DB.QueryRow("SELECT COUNT(*) FROM projects WHERE "+where, args...).Scan(&n)
	return n, err
}

// Get 按 ID 查询单条，不存在返回 nil。
func (s *Store) Get(id int64) (Project, error) {
	rows, err := s.DB.Query("SELECT "+selectColumns+" FROM projects WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	return scanRow(rows)
}

// Create 新建项目。body 键为 JSON 字段名，未知字段忽略。
func (s *Store) Create(body map[string]any) (int64, error) {
	names, marks, args := []string{}, []string{}, []any{}
	for _, c := range Columns {
		v, ok := body[c.JSON]
		if !ok || v == nil || strings.TrimSpace(fmt.Sprint(v)) == "" {
			continue
		}
		names = append(names, c.Name)
		marks = append(marks, "?")
		args = append(args, v)
	}
	if len(names) == 0 {
		return 0, fmt.Errorf("没有可写入的字段")
	}
	res, err := s.DB.Exec("INSERT INTO projects ("+strings.Join(names, ", ")+") VALUES ("+strings.Join(marks, ", ")+")", args...)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Update 修改项目。工号/id 不在白名单，无法修改。
func (s *Store) Update(id int64, body map[string]any) error {
	sets, args := []string{}, []any{}
	for _, c := range Columns {
		v, ok := body[c.JSON]
		if !ok {
			continue
		}
		sets = append(sets, c.Name+" = ?")
		if v == nil || strings.TrimSpace(fmt.Sprint(v)) == "" {
			args = append(args, nil) // 允许清空字段
		} else {
			args = append(args, v)
		}
	}
	if len(sets) == 0 {
		return fmt.Errorf("没有可更新的字段")
	}
	args = append(args, id)
	_, err := s.DB.Exec("UPDATE projects SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	return err
}

// Delete 删除项目（PMS 是项目档案，允许删除；与固定资产/员工不同）。
func (s *Store) Delete(id int64) error {
	_, err := s.DB.Exec("DELETE FROM projects WHERE id = ?", id)
	return err
}

// Dashboard 返回项目数与按状态分组的统计。
func (s *Store) Dashboard() (map[string]any, error) {
	out := map[string]any{}
	var total int
	if err := s.DB.QueryRow("SELECT COUNT(*) FROM projects").Scan(&total); err != nil {
		return nil, err
	}
	out["total"] = total
	rows, err := s.DB.Query("SELECT project_status, COUNT(*) FROM projects GROUP BY project_status")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	statuses := []map[string]any{}
	for rows.Next() {
		var name sql.NullString
		var n int
		if err := rows.Scan(&name, &n); err != nil {
			return nil, err
		}
		statuses = append(statuses, map[string]any{"status": name.String, "count": n})
	}
	out["statuses"] = statuses
	return out, rows.Err()
}

// KnownField 用于 API 层校验请求字段。
func KnownField(name string) bool {
	_, ok := jsonToColumn[name]
	return ok
}
