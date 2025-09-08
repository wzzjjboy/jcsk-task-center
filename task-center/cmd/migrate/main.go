package main

import (
	"database/sql"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"task-center/internal/config"

	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/conf"
)

type Migration struct {
	Version   string
	Name      string
	UpSQL     string
	DownSQL   string
	AppliedAt *time.Time
}

type Migrator struct {
	db     *sql.DB
	config *config.Config
}

func main() {
	var (
		configFile = flag.String("f", "etc/callbacktasksystemapi.yaml", "配置文件路径")
		action     = flag.String("action", "up", "迁移操作: up, down, status, create")
		steps      = flag.Int("steps", 0, "迁移步数 (0表示全部)")
		name       = flag.String("name", "", "创建迁移时的名称")
	)
	flag.Parse()

	// 加载配置
	var c config.Config
	if err := conf.Load(*configFile, &c); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 创建迁移器
	migrator, err := NewMigrator(&c)
	if err != nil {
		log.Fatalf("Failed to create migrator: %v", err)
	}
	defer migrator.Close()

	// 执行操作
	switch *action {
	case "up":
		if err := migrator.Up(*steps); err != nil {
			log.Fatalf("Migration up failed: %v", err)
		}
	case "down":
		if err := migrator.Down(*steps); err != nil {
			log.Fatalf("Migration down failed: %v", err)
		}
	case "status":
		if err := migrator.Status(); err != nil {
			log.Fatalf("Migration status failed: %v", err)
		}
	case "create":
		if *name == "" {
			log.Fatal("Migration name is required for create action")
		}
		if err := migrator.Create(*name); err != nil {
			log.Fatalf("Migration create failed: %v", err)
		}
	default:
		log.Fatalf("Unknown action: %s", *action)
	}
}

func NewMigrator(config *config.Config) (*Migrator, error) {
	// 解析DSN
	cfg, err := mysql.ParseDSN(config.Database.DSN)
	if err != nil {
		return nil, fmt.Errorf("failed to parse DSN: %w", err)
	}

	// 先连接到MySQL服务器（不指定数据库）
	serverDSN := fmt.Sprintf("%s:%s@tcp(%s)/", cfg.User, cfg.Passwd, cfg.Addr)
	serverDB, err := sql.Open("mysql", serverDSN)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL server: %w", err)
	}

	// 创建数据库（如果不存在）
	_, err = serverDB.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", cfg.DBName))
	if err != nil {
		serverDB.Close()
		return nil, fmt.Errorf("failed to create database: %w", err)
	}
	serverDB.Close()

	// 连接到目标数据库
	db, err := sql.Open("mysql", config.Database.DSN)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	migrator := &Migrator{
		db:     db,
		config: config,
	}

	// 初始化迁移表
	if err := migrator.initMigrationTable(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to init migration table: %w", err)
	}

	return migrator, nil
}

func (m *Migrator) Close() error {
	if m.db != nil {
		return m.db.Close()
	}
	return nil
}

func (m *Migrator) initMigrationTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(255) PRIMARY KEY,
		applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_applied_at (applied_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
	`
	_, err := m.db.Exec(query)
	return err
}

func (m *Migrator) Up(steps int) error {
	migrations, err := m.loadMigrations()
	if err != nil {
		return err
	}

	applied, err := m.getAppliedMigrations()
	if err != nil {
		return err
	}

	// 过滤未应用的迁移
	var pending []Migration
	for _, migration := range migrations {
		if _, exists := applied[migration.Version]; !exists {
			pending = append(pending, migration)
		}
	}

	if len(pending) == 0 {
		fmt.Println("No pending migrations")
		return nil
	}

	// 限制步数
	if steps > 0 && steps < len(pending) {
		pending = pending[:steps]
	}

	fmt.Printf("Applying %d migrations...\n", len(pending))

	for _, migration := range pending {
		fmt.Printf("Applying migration %s: %s\n", migration.Version, migration.Name)
		
		tx, err := m.db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		// 执行迁移SQL
		if _, err := tx.Exec(migration.UpSQL); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute migration %s: %w", migration.Version, err)
		}

		// 记录迁移
		if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", migration.Version); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to record migration %s: %w", migration.Version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration %s: %w", migration.Version, err)
		}

		fmt.Printf("✅ Applied migration %s\n", migration.Version)
	}

	fmt.Println("All migrations applied successfully!")
	return nil
}

func (m *Migrator) Down(steps int) error {
	if steps <= 0 {
		return fmt.Errorf("steps must be greater than 0 for down migration")
	}

	applied, err := m.getAppliedMigrations()
	if err != nil {
		return err
	}

	if len(applied) == 0 {
		fmt.Println("No migrations to rollback")
		return nil
	}

	// 获取最近应用的迁移
	var versions []string
	for version := range applied {
		versions = append(versions, version)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(versions)))

	if steps > len(versions) {
		steps = len(versions)
	}

	migrations, err := m.loadMigrations()
	if err != nil {
		return err
	}

	migrationMap := make(map[string]Migration)
	for _, migration := range migrations {
		migrationMap[migration.Version] = migration
	}

	fmt.Printf("Rolling back %d migrations...\n", steps)

	for i := 0; i < steps; i++ {
		version := versions[i]
		migration, exists := migrationMap[version]
		if !exists {
			return fmt.Errorf("migration file not found for version %s", version)
		}

		fmt.Printf("Rolling back migration %s: %s\n", migration.Version, migration.Name)

		tx, err := m.db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		// 执行回滚SQL
		if migration.DownSQL != "" {
			if _, err := tx.Exec(migration.DownSQL); err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to rollback migration %s: %w", migration.Version, err)
			}
		}

		// 删除迁移记录
		if _, err := tx.Exec("DELETE FROM schema_migrations WHERE version = ?", migration.Version); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to remove migration record %s: %w", migration.Version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit rollback %s: %w", migration.Version, err)
		}

		fmt.Printf("✅ Rolled back migration %s\n", migration.Version)
	}

	fmt.Println("Rollback completed successfully!")
	return nil
}

func (m *Migrator) Status() error {
	migrations, err := m.loadMigrations()
	if err != nil {
		return err
	}

	applied, err := m.getAppliedMigrations()
	if err != nil {
		return err
	}

	fmt.Println("Migration Status:")
	fmt.Println("================")

	for _, migration := range migrations {
		status := "Pending"
		appliedAt := ""
		if appliedTime, exists := applied[migration.Version]; exists {
			status = "Applied"
			appliedAt = appliedTime.Format("2006-01-02 15:04:05")
		}

		fmt.Printf("%-20s %-10s %-20s %s\n", migration.Version, status, appliedAt, migration.Name)
	}

	return nil
}

func (m *Migrator) Create(name string) error {
	// 生成版本号（时间戳格式）
	version := time.Now().Format("20060102150405")
	
	// 清理名称
	name = strings.ReplaceAll(strings.ToLower(name), " ", "_")
	
	filename := fmt.Sprintf("%s_%s.sql", version, name)
	filepath := filepath.Join("migrations", filename)

	// 创建迁移文件模板
	template := fmt.Sprintf(`-- Migration: %s
-- Created at: %s

-- +migrate Up
-- 在这里编写向上迁移的SQL语句


-- +migrate Down
-- 在这里编写向下迁移的SQL语句（回滚）

`, name, time.Now().Format("2006-01-02 15:04:05"))

	if err := os.WriteFile(filepath, []byte(template), 0644); err != nil {
		return fmt.Errorf("failed to create migration file: %w", err)
	}

	fmt.Printf("Created migration file: %s\n", filepath)
	return nil
}

func (m *Migrator) loadMigrations() ([]Migration, error) {
	var migrations []Migration

	err := filepath.WalkDir("migrations", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() || !strings.HasSuffix(path, ".sql") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		migration, err := parseMigrationFile(path, string(content))
		if err != nil {
			return err
		}

		migrations = append(migrations, migration)
		return nil
	})

	if err != nil {
		return nil, err
	}

	// 按版本排序
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	return migrations, nil
}

func (m *Migrator) getAppliedMigrations() (map[string]*time.Time, error) {
	rows, err := m.db.Query("SELECT version, applied_at FROM schema_migrations ORDER BY version")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]*time.Time)
	for rows.Next() {
		var version string
		var appliedAt time.Time
		if err := rows.Scan(&version, &appliedAt); err != nil {
			return nil, err
		}
		applied[version] = &appliedAt
	}

	return applied, rows.Err()
}

func parseMigrationFile(filename, content string) (Migration, error) {
	// 从文件名提取版本和名称
	basename := filepath.Base(filename)
	basename = strings.TrimSuffix(basename, ".sql")
	
	parts := strings.SplitN(basename, "_", 2)
	if len(parts) != 2 {
		return Migration{}, fmt.Errorf("invalid migration filename format: %s", filename)
	}

	version := parts[0]
	name := strings.ReplaceAll(parts[1], "_", " ")

	// 解析SQL内容
	upSQL, downSQL := parseSQLContent(content)

	return Migration{
		Version: version,
		Name:    name,
		UpSQL:   upSQL,
		DownSQL: downSQL,
	}, nil
}

func parseSQLContent(content string) (upSQL, downSQL string) {
	lines := strings.Split(content, "\n")
	var currentSection string
	var upLines, downLines []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		
		if strings.Contains(line, "+migrate Up") {
			currentSection = "up"
			continue
		} else if strings.Contains(line, "+migrate Down") {
			currentSection = "down"
			continue
		}

		// 跳过注释和空行
		if strings.HasPrefix(line, "--") || line == "" {
			continue
		}

		switch currentSection {
		case "up":
			upLines = append(upLines, line)
		case "down":
			downLines = append(downLines, line)
		}
	}

	return strings.Join(upLines, "\n"), strings.Join(downLines, "\n")
}
