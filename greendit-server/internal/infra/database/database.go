// Package database 提供数据库连接和管理功能
// 负责建立与PostgreSQL数据库的连接，并提供全局访问接口
package database

import (
	"context"
	"fmt" // 格式化输出包
	"strings"
	"time"

	"greendit-server/internal/infra/config" // 配置管理包
	"greendit-server/internal/infra/logger" // 日志管理包

	"go.uber.org/zap"
	"gorm.io/driver/postgres"        // GORM PostgreSQL驱动
	"gorm.io/gorm"                   // GORM ORM库
	gormlogger "gorm.io/gorm/logger" // GORM日志器
)

// Connect 建立数据库连接
// 该函数根据提供的配置创建到PostgreSQL数据库的连接
// 参数：
//
//	cfg: 数据库配置，包含主机、端口、用户名、密码等信息
//
// 返回：
//
//	*gorm.DB: GORM数据库实例
//	error: 连接过程中的错误信息
func Connect(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	// 构建PostgreSQL数据源Name(DSN)
	// DSN包含连接数据库所需的所有信息
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfg.Host,     // 数据库服务器主机地址
		cfg.User,     // 数据库用户名
		cfg.Password, // 数据库密码
		cfg.DBName,   // 要连接的数据库名称
		cfg.Port,     // 数据库服务器端口
		cfg.SSLMode,  // SSL连接模式
	)

	// 创建自定义GORM日志器
	customLogger := &CustomGORMLogger{}

	// 使用GORM打开数据库连接
	// 使用自定义日志器记录SQL操作
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: customLogger, // 使用自定义日志器
	})

	if err != nil {
		// 连接失败，返回包装后的错误信息
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 获取底层的sql.DB对象，用于配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	// 配置连接池参数
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)                                    // 最大打开连接数
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)                                    // 最大空闲连接数
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second) // 连接最大生命周期
	sqlDB.SetConnMaxIdleTime(time.Duration(cfg.ConnMaxIdleTime) * time.Second) // 连接最大空闲时间

	// 连接成功，记录日志
	logger.LogStartup("database", map[string]interface{}{
		"host":               cfg.Host,
		"port":               cfg.Port,
		"database":           cfg.DBName,
		"ssl_mode":           cfg.SSLMode,
		"max_open_conns":     cfg.MaxOpenConns,
		"max_idle_conns":     cfg.MaxIdleConns,
		"conn_max_lifetime":  cfg.ConnMaxLifetime,
		"conn_max_idle_time": cfg.ConnMaxIdleTime,
	})

	return db, nil
}

// CustomGORMLogger 自定义GORM日志器结构体
type CustomGORMLogger struct{}

// LogMode 实现gormlogger.Interface接口
func (l *CustomGORMLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	return l
}

// Info 记录信息级别日志
func (l *CustomGORMLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	logger.Infof(msg, data...)
}

// Warn 记录警告级别日志
func (l *CustomGORMLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	logger.Warnf(msg, data...)
}

// Error 记录错误级别日志
func (l *CustomGORMLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	logger.Errorf(msg, data...)
}

// Trace 记录SQL跟踪日志
func (l *CustomGORMLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()

	// 记录SQL执行日志
	fields := []zap.Field{
		zap.String("sql", sql),
		zap.Int64("rows_affected", rows),
		zap.Int64("duration_ms", elapsed.Milliseconds()),
	}

	if err != nil {
		fields = append(fields, zap.Error(err))
		logger.Error("SQL execution failed", fields...)
	} else {
		logger.Debug("SQL execution completed", fields...)
	}

	// 记录数据库操作日志
	// 尝试从SQL中提取表名
	tableName := extractTableName(sql)
	if tableName == "" {
		tableName = "unknown"
	}
	logger.LogDatabaseOperation("sql_query", tableName, rows, elapsed.Milliseconds(), err)
}

// extractTableName 从SQL语句中提取表名
func extractTableName(sql string) string {
	// 简化版本，只处理常见情况
	if strings.Contains(sql, "FROM ") {
		// 简单的FROM子句匹配
		fromParts := strings.Split(sql, "FROM ")
		if len(fromParts) > 1 {
			tablePart := strings.TrimSpace(fromParts[1])
			// 提取表名（第一个单词）
			if spaceIndex := strings.IndexAny(tablePart, " \n\r\t"); spaceIndex != -1 {
				tableName := strings.TrimSpace(tablePart[:spaceIndex])
				return strings.Trim(tableName, "`\"")
			}
			return strings.Trim(tablePart, "`\"")
		}
	}
	return "unknown"
}
