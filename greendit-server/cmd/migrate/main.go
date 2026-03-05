// Package main 提供数据库迁移 CLI 工具
//
// 基于 golang-migrate/migrate 实现版本化数据库迁移，替代 GORM AutoMigrate
//
// 用法：
//
//	go run ./cmd/migrate <命令> [参数]
//
// 可用命令：
//
//	up          执行所有未应用的迁移
//	down        回滚所有迁移（危险！将删除所有数据）
//	step N      向上迁移 N 步（N 为负数则回滚）
//	version     查看当前迁移版本
//	force V     强制设置版本号（用于修复脏状态）
//	create 名称 创建新的迁移文件对（up/down）
//
// 示例：
//
//	go run ./cmd/migrate up                  # 执行所有迁移
//	go run ./cmd/migrate step 1              # 向上迁移 1 步
//	go run ./cmd/migrate step -- -1          # 回滚 1 步
//	go run ./cmd/migrate version             # 查看当前版本
//	go run ./cmd/migrate force 5             # 强制设置版本为 5
//	go run ./cmd/migrate create add_index    # 创建新迁移文件
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"greendit-server/internal/infra/config"
	"greendit-server/internal/infra/database"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/migration"
)

// migrationsDir 迁移文件目录（相对于项目根目录）
const migrationsDir = "migrations"

// main 是程序入口
func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	// create 命令不需要数据库连接，单独处理
	if command == "create" {
		handleCreate()
		return
	}

	// 初始化日志（控制台模式，便于 CLI 阅读）
	if err := logger.Init(&logger.LogConfig{
		Level:       "info",
		Format:      "console",
		Output:      "stdout",
		Development: true,
	}); err != nil {
		exitWithError(fmt.Sprintf("初始化日志失败: %v", err))
	}

	// 加载配置并连接数据库
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		exitWithError(fmt.Sprintf("配置校验失败: %v", err))
	}

	db, err := database.Connect(&cfg.Database)
	if err != nil {
		exitWithError(fmt.Sprintf("连接数据库失败: %v", err))
	}

	// 创建迁移器（使用文件系统目录）
	mg, err := migration.New(db, os.DirFS(migrationsDir), ".")
	if err != nil {
		exitWithError(fmt.Sprintf("初始化迁移器失败: %v", err))
	}

	// 根据子命令分发执行
	switch command {
	case "up":
		handleUp(mg)
	case "down":
		handleDown(mg)
	case "step":
		handleStep(mg)
	case "version":
		handleVersion(mg)
	case "force":
		handleForce(mg)
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

// handleUp 执行所有未应用的迁移
func handleUp(mg *migration.Migrator) {
	if err := mg.Up(); err != nil {
		exitWithError(fmt.Sprintf("迁移失败: %v", err))
	}
	fmt.Println("迁移执行成功")
}

// handleDown 回滚所有迁移（需二次确认）
func handleDown(mg *migration.Migrator) {
	fmt.Print("警告：此操作将回滚所有迁移并删除数据，是否继续？(yes/no): ")
	var answer string
	fmt.Scanln(&answer)
	if answer != "yes" {
		fmt.Println("已取消")
		return
	}

	if err := mg.Down(); err != nil {
		exitWithError(fmt.Sprintf("回滚失败: %v", err))
	}
	fmt.Println("所有迁移已回滚")
}

// handleStep 执行指定步数的迁移
func handleStep(mg *migration.Migrator) {
	if len(os.Args) < 3 {
		exitWithError("step 命令需要指定步数，例如: step 1 或 step -- -1")
	}

	n, err := strconv.Atoi(os.Args[2])
	if err != nil {
		exitWithError(fmt.Sprintf("无效的步数: %s", os.Args[2]))
	}

	if err := mg.Steps(n); err != nil {
		exitWithError(fmt.Sprintf("步进迁移失败: %v", err))
	}

	version, dirty, err := mg.Version()
	if err != nil {
		fmt.Printf("步进迁移完成（无法获取版本信息: %v）\n", err)
		return
	}
	fmt.Printf("步进迁移完成 — 当前版本: %d, 脏状态: %v\n", version, dirty)
}

// handleVersion 查看当前迁移版本
func handleVersion(mg *migration.Migrator) {
	version, dirty, err := mg.Version()
	if err != nil {
		exitWithError(fmt.Sprintf("获取版本失败: %v", err))
	}

	if version == 0 {
		fmt.Println("尚未执行任何迁移")
		return
	}

	fmt.Printf("当前版本: %d\n", version)
	if dirty {
		fmt.Println("状态: 脏 (dirty) — 上次迁移未正常完成，请使用 force 命令修复")
	} else {
		fmt.Println("状态: 正常")
	}
}

// handleForce 强制设置迁移版本
func handleForce(mg *migration.Migrator) {
	if len(os.Args) < 3 {
		exitWithError("force 命令需要指定版本号，例如: force 5 或 force -1（清除版本记录）")
	}

	v, err := strconv.Atoi(os.Args[2])
	if err != nil {
		exitWithError(fmt.Sprintf("无效的版本号: %s", os.Args[2]))
	}

	if err := mg.Force(v); err != nil {
		exitWithError(fmt.Sprintf("强制设置版本失败: %v", err))
	}
	fmt.Printf("已强制设置迁移版本为: %d\n", v)
}

// handleCreate 创建新的迁移文件对（up.sql + down.sql）
func handleCreate() {
	if len(os.Args) < 3 {
		exitWithError("create 命令需要指定迁移名称，例如: create add_user_avatar")
	}

	name := os.Args[2]

	// 使用 Unix 时间戳作为版本号，避免多人协作时版本冲突
	version := time.Now().Unix()

	upFile := filepath.Join(migrationsDir, fmt.Sprintf("%06d_%s.up.sql", version, name))
	downFile := filepath.Join(migrationsDir, fmt.Sprintf("%06d_%s.down.sql", version, name))

	header := fmt.Sprintf("-- %06d_%s", version, name)

	if err := os.WriteFile(upFile, []byte(header+".up.sql\n-- TODO: 编写向上迁移 SQL\n\n"), 0644); err != nil {
		exitWithError(fmt.Sprintf("创建文件失败: %v", err))
	}
	if err := os.WriteFile(downFile, []byte(header+".down.sql\n-- TODO: 编写回滚 SQL\n\n"), 0644); err != nil {
		exitWithError(fmt.Sprintf("创建文件失败: %v", err))
	}

	fmt.Printf("已创建迁移文件:\n  %s\n  %s\n", upFile, downFile)
}

// printUsage 打印使用帮助
func printUsage() {
	fmt.Fprintln(os.Stderr, `Greendit 数据库迁移工具

用法: go run ./cmd/migrate <命令> [参数]

可用命令:
  up          执行所有未应用的迁移
  down        回滚所有迁移（危险操作，需确认）
  step N      向上迁移 N 步（N < 0 则回滚，需用 -- 分隔）
  version     查看当前迁移版本和状态
  force V     强制设置版本号（修复脏状态，-1 清除记录）
  create NAME 创建新的迁移文件对

示例:
  go run ./cmd/migrate up
  go run ./cmd/migrate step 1
  go run ./cmd/migrate step -- -1
  go run ./cmd/migrate version
  go run ./cmd/migrate force 5
  go run ./cmd/migrate create add_user_avatar`)
}

// exitWithError 输出错误信息并退出
func exitWithError(msg string) {
	fmt.Fprintln(os.Stderr, "错误:", msg)
	os.Exit(1)
}
