// Package migration 提供数据库版本化迁移功能
//
// 基于 golang-migrate/migrate 实现，支持以下核心能力：
//   - SQL 文件版本化管理（up/down 双向迁移）
//   - 事务安全的迁移执行
//   - 嵌入式迁移文件（通过 io/fs.FS 注入）
//   - 迁移状态查询与脏状态修复
package migration

import (
	"errors"
	"fmt"
	"io/fs"

	"greendit-server/internal/infra/logger"

	"github.com/golang-migrate/migrate/v4"
	pgmigrate "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Migrator 封装 golang-migrate 实例，提供简洁的迁移操作接口
type Migrator struct {
	m *migrate.Migrate
}

// New 基于 GORM 数据库连接创建迁移器
//
// 参数：
//   - db: GORM 数据库连接（将从中提取底层 *sql.DB）
//   - migrationsFS: 包含迁移 SQL 文件的文件系统（通常由 embed.FS 提供）
//   - subDir: 迁移文件在 FS 中的子目录路径（如 "." 根目录）
//
// 返回创建的迁移器实例或错误
func New(db *gorm.DB, migrationsFS fs.FS, subDir string) (*Migrator, error) {
	// 从 GORM 获取底层 *sql.DB
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取底层数据库连接失败: %w", err)
	}

	// 创建迁移文件源（从文件系统读取）
	source, err := iofs.New(migrationsFS, subDir)
	if err != nil {
		return nil, fmt.Errorf("初始化迁移文件源失败: %w", err)
	}

	// 创建 PostgreSQL 数据库驱动
	driver, err := pgmigrate.WithInstance(sqlDB, &pgmigrate.Config{})
	if err != nil {
		return nil, fmt.Errorf("初始化数据库驱动失败: %w", err)
	}

	// 创建 migrate 实例
	m, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
	if err != nil {
		return nil, fmt.Errorf("创建迁移器失败: %w", err)
	}

	return &Migrator{m: m}, nil
}

// Up 执行所有未应用的向上迁移
// 如果数据库已是最新版本，返回 nil（不视为错误）
func (mg *Migrator) Up() error {
	logger.Info("开始执行数据库迁移 (up)")

	err := mg.m.Up()
	if errors.Is(err, migrate.ErrNoChange) {
		logger.Info("数据库已是最新版本，无需迁移")
		return nil
	}
	if err != nil {
		return fmt.Errorf("迁移执行失败: %w", err)
	}

	version, dirty, _ := mg.m.Version()
	logger.Info("数据库迁移完成",
		zap.Uint("version", version),
		zap.Bool("dirty", dirty),
	)
	return nil
}

// Down 回滚所有已应用的迁移（危险操作，仅用于开发/测试）
// 如果无迁移可回滚，返回 nil
func (mg *Migrator) Down() error {
	logger.Warn("开始回滚所有迁移 (down) — 此操作将删除所有数据")

	err := mg.m.Down()
	if errors.Is(err, migrate.ErrNoChange) {
		logger.Info("无迁移可回滚")
		return nil
	}
	if err != nil {
		return fmt.Errorf("迁移回滚失败: %w", err)
	}

	logger.Info("所有迁移已回滚")
	return nil
}

// Steps 执行指定步数的迁移
// n > 0 向上迁移 n 步，n < 0 向下回滚 n 步
func (mg *Migrator) Steps(n int) error {
	logger.Info("执行步进迁移", zap.Int("steps", n))

	err := mg.m.Steps(n)
	if errors.Is(err, migrate.ErrNoChange) {
		logger.Info("无迁移可执行")
		return nil
	}
	if err != nil {
		return fmt.Errorf("步进迁移失败: %w", err)
	}

	version, dirty, _ := mg.m.Version()
	logger.Info("步进迁移完成",
		zap.Uint("version", version),
		zap.Bool("dirty", dirty),
	)
	return nil
}

// Version 返回当前迁移版本和脏状态
// 如果尚未执行任何迁移，返回 (0, false, nil)
func (mg *Migrator) Version() (version uint, dirty bool, err error) {
	version, dirty, err = mg.m.Version()
	if errors.Is(err, migrate.ErrNoChange) {
		return 0, false, nil
	}
	return version, dirty, err
}

// Force 强制设置数据库迁移版本（不执行任何 SQL）
// 用于修复脏状态（dirty=true）的数据库
//
// 参数：
//   - version: 要设置的版本号（-1 清除版本记录）
func (mg *Migrator) Force(version int) error {
	logger.Warn("强制设置迁移版本", zap.Int("version", version))

	if err := mg.m.Force(version); err != nil {
		return fmt.Errorf("强制设置版本失败: %w", err)
	}

	logger.Info("迁移版本已强制设置", zap.Int("version", version))
	return nil
}

// Close 释放迁移器持有的资源
func (mg *Migrator) Close() error {
	srcErr, dbErr := mg.m.Close()
	if srcErr != nil {
		return fmt.Errorf("关闭迁移文件源失败: %w", srcErr)
	}
	if dbErr != nil {
		return fmt.Errorf("关闭数据库驱动失败: %w", dbErr)
	}
	return nil
}
