// Package logger 统一日志管理
package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	// Logger 全局日志实例
	Logger *zap.Logger
	// Sugar 语法糖日志实例，提供更便捷的API
	Sugar *zap.SugaredLogger
)

// LogConfig 日志配置结构体
type LogConfig struct {
	Level       string // 日志级别: debug, info, warn, error, dpanic, panic, fatal
	Format      string // 日志格式: json, console
	Output      string // 输出目标: stdout, stderr, file
	FilePath    string // 文件输出路径
	Development bool   // 是否为开发模式
	// 日志轮转配置
	MaxSize    int  // 单个日志文件最大大小(MB)，默认100MB
	MaxAge     int  // 日志文件保留天数，默认30天
	MaxBackups int  // 最多保留的旧日志文件数量，默认10个
	Compress   bool // 是否压缩旧日志文件，默认true
}

// DefaultConfig 返回默认日志配置
func DefaultConfig() *LogConfig {
	return &LogConfig{
		Level:       "info",
		Format:      "json",
		Output:      "stdout",
		FilePath:    "",
		Development: false,
	}
}

// Init 初始化全局日志器
func Init(config *LogConfig) error {
	// 解析日志级别
	level, err := zapcore.ParseLevel(config.Level)
	if err != nil {
		return err
	}

	// 配置编码器
	var encoderConfig zapcore.EncoderConfig
	if config.Development {
		encoderConfig = zap.NewDevelopmentEncoderConfig()
	} else {
		encoderConfig = zap.NewProductionEncoderConfig()
	}

	// 设置时间格式
	encoderConfig.TimeKey = "timestamp"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	// 创建编码器
	var encoder zapcore.Encoder
	switch config.Format {
	case "console":
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	case "json":
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	default:
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	}

	// 配置输出目标
	var writeSyncer zapcore.WriteSyncer
	switch config.Output {
	case "stdout":
		writeSyncer = zapcore.AddSync(os.Stdout)
	case "stderr":
		writeSyncer = zapcore.AddSync(os.Stderr)
	case "file":
		writeSyncer, err = createFileWriteSyncer(config)
		if err != nil {
			return err
		}
	default:
		writeSyncer = zapcore.AddSync(os.Stdout)
	}

	// 创建核心
	core := zapcore.NewCore(encoder, writeSyncer, level)

	// 创建日志器
	if config.Development {
		Logger = zap.New(core, zap.Development(), zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	} else {
		Logger = zap.New(core, zap.AddCaller())
	}

	// 创建语法糖日志器
	Sugar = Logger.Sugar()

	return nil
}

// GetLogger 获取全局日志器实例
func GetLogger() *zap.Logger {
	if Logger == nil {
		// 如果未初始化，使用默认配置
		_ = Init(DefaultConfig())
	}
	return Logger
}

// GetSugar 获取语法糖日志器实例
func GetSugar() *zap.SugaredLogger {
	if Sugar == nil {
		// 如果未初始化，使用默认配置
		_ = Init(DefaultConfig())
	}
	return Sugar
}

// Close 关闭日志器，确保所有日志都被写入
func Close() error {
	if Logger != nil {
		return Logger.Sync()
	}
	return nil
}

// 便捷方法 - 结构化日志

// Debug 输出结构化调试日志
func Debug(msg string, fields ...zap.Field) {
	GetLogger().Debug(msg, fields...)
}

// Info 输出结构化信息日志
func Info(msg string, fields ...zap.Field) {
	GetLogger().Info(msg, fields...)
}

// Warn 输出结构化告警日志
func Warn(msg string, fields ...zap.Field) {
	GetLogger().Warn(msg, fields...)
}

// Error 输出结构化错误日志
func Error(msg string, fields ...zap.Field) {
	GetLogger().Error(msg, fields...)
}

// Fatal 输出致命日志并终止进程
func Fatal(msg string, fields ...zap.Field) {
	GetLogger().Fatal(msg, fields...)
}

// Panic 输出日志后触发 panic
func Panic(msg string, fields ...zap.Field) {
	GetLogger().Panic(msg, fields...)
}

// 便捷方法 - 语法糖日志

// Debugf 以模板格式输出调试日志
func Debugf(template string, args ...interface{}) {
	GetSugar().Debugf(template, args...)
}

// Infof 以模板格式输出信息日志
func Infof(template string, args ...interface{}) {
	GetSugar().Infof(template, args...)
}

// Warnf 以模板格式输出告警日志
func Warnf(template string, args ...interface{}) {
	GetSugar().Warnf(template, args...)
}

// Errorf 以模板格式输出错误日志
func Errorf(template string, args ...interface{}) {
	GetSugar().Errorf(template, args...)
}

// Fatalf 以模板格式输出致命日志并终止进程
func Fatalf(template string, args ...interface{}) {
	GetSugar().Fatalf(template, args...)
}

// Panicf 以模板格式输出日志后触发 panic
func Panicf(template string, args ...interface{}) {
	GetSugar().Panicf(template, args...)
}

// Debugw 以键值对输出调试日志
func Debugw(msg string, keysAndValues ...interface{}) {
	GetSugar().Debugw(msg, keysAndValues...)
}

// Infow 以键值对输出信息日志
func Infow(msg string, keysAndValues ...interface{}) {
	GetSugar().Infow(msg, keysAndValues...)
}

// Warnw 以键值对输出告警日志
func Warnw(msg string, keysAndValues ...interface{}) {
	GetSugar().Warnw(msg, keysAndValues...)
}

// Errorw 以键值对输出错误日志
func Errorw(msg string, keysAndValues ...interface{}) {
	GetSugar().Errorw(msg, keysAndValues...)
}

// Fatalw 以键值对输出致命日志并终止进程
func Fatalw(msg string, keysAndValues ...interface{}) {
	GetSugar().Fatalw(msg, keysAndValues...)
}

// Panicw 以键值对输出日志后触发 panic
func Panicw(msg string, keysAndValues ...interface{}) {
	GetSugar().Panicw(msg, keysAndValues...)
}

// 业务相关的日志便捷方法

// LogRequest 记录HTTP请求日志
func LogRequest(method, path, ip, userAgent string, userID uint, statusCode int, duration int64) {
	fields := []zap.Field{
		zap.String("method", method),
		zap.String("path", path),
		zap.String("ip", ip),
		zap.String("user_agent", userAgent),
		zap.Int("status", statusCode),
		zap.Int64("duration_ms", duration),
	}

	if userID > 0 {
		fields = append(fields, zap.Uint("user_id", userID))
	}

	if statusCode >= 500 {
		Error("HTTP request completed with server error", fields...)
	} else if statusCode >= 400 {
		Warn("HTTP request completed with client error", fields...)
	} else {
		Info("HTTP request completed successfully", fields...)
	}
}

// LogDatabaseOperation 记录数据库操作日志
func LogDatabaseOperation(operation, table string, affectedRows int64, duration int64, err error) {
	fields := []zap.Field{
		zap.String("operation", operation),
		zap.String("table", table),
		zap.Int64("affected_rows", affectedRows),
		zap.Int64("duration_ms", duration),
	}

	if err != nil {
		fields = append(fields, zap.Error(err))
		Error("Database operation failed", fields...)
	} else {
		Debug("Database operation completed", fields...)
	}
}

// LogAuth 记录认证相关日志
func LogAuth(action string, userID uint, ip string, success bool, reason string) {
	fields := []zap.Field{
		zap.String("action", action),
		zap.Uint("user_id", userID),
		zap.String("ip", ip),
		zap.Bool("success", success),
	}

	if reason != "" {
		fields = append(fields, zap.String("reason", reason))
	}

	if success {
		Info("Authentication successful", fields...)
	} else {
		Warn("Authentication failed", fields...)
	}
}

// LogBusinessOperation 记录业务操作日志
func LogBusinessOperation(operation, entity string, entityID uint, userID uint, details map[string]interface{}) {
	fields := []zap.Field{
		zap.String("operation", operation),
		zap.String("entity", entity),
		zap.Uint("entity_id", entityID),
		zap.Uint("user_id", userID),
	}

	for k, v := range details {
		fields = append(fields, zap.Any(k, v))
	}

	Info("Business operation completed", fields...)
}

// LogError 记录详细错误信息
func LogError(err error, context string, fields ...zap.Field) {
	allFields := []zap.Field{
		zap.String("context", context),
		zap.Error(err),
	}
	allFields = append(allFields, fields...)

	Error("Error occurred", allFields...)
}

// LogStartup 记录应用启动日志
func LogStartup(component string, config map[string]interface{}) {
	fields := []zap.Field{
		zap.String("component", component),
	}

	for k, v := range config {
		fields = append(fields, zap.Any(k, v))
	}

	Info("Component initialized", fields...)
}

// LogPerformance 记录性能相关日志
func LogPerformance(operation string, duration int64, details map[string]interface{}) {
	fields := []zap.Field{
		zap.String("operation", operation),
		zap.Int64("duration_ms", duration),
	}

	for k, v := range details {
		fields = append(fields, zap.Any(k, v))
	}

	if duration > 1000 { // 超过1秒记录为警告
		Warn("Slow operation detected", fields...)
	} else {
		Debug("Performance metric", fields...)
	}
}

// createFileWriteSyncer 创建文件输出同步器，支持时间戳命名和日志轮转
func createFileWriteSyncer(config *LogConfig) (zapcore.WriteSyncer, error) {
	if config.FilePath == "" {
		config.FilePath = "logs/app.log"
	}

	// 设置默认的轮转配置
	if config.MaxSize == 0 {
		config.MaxSize = 100 // 100MB
	}
	if config.MaxAge == 0 {
		config.MaxAge = 30 // 30天
	}
	if config.MaxBackups == 0 {
		config.MaxBackups = 10 // 最多保留10个文件
	}

	// 创建带时间戳的日志文件名
	timestampedPath := createTimestampedLogPath(config.FilePath)

	// 确保目录存在
	dir := filepath.Dir(timestampedPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// 使用lumberjack进行日志轮转
	lumberJackLogger := &lumberjack.Logger{
		Filename:   timestampedPath,
		MaxSize:    config.MaxSize,    // 单个文件最大大小(MB)
		MaxAge:     config.MaxAge,     // 日志文件保留天数
		MaxBackups: config.MaxBackups, // 最多保留的旧文件数量
		Compress:   config.Compress,   // 是否压缩旧文件
		LocalTime:  true,              // 使用本地时间
	}

	return zapcore.AddSync(lumberJackLogger), nil
}

// createTimestampedLogPath 创建带时间戳的日志文件路径
func createTimestampedLogPath(originalPath string) string {
	now := time.Now()
	dir := filepath.Dir(originalPath)
	ext := filepath.Ext(originalPath)
	base := filepath.Base(originalPath)

	// 移除扩展名，获取基础文件名
	if ext != "" {
		base = base[:len(base)-len(ext)]
	}

	// 生成时间戳格式：app_20250109_143022.log
	timestamp := now.Format("20060102_150405")
	filename := fmt.Sprintf("%s_%s%s", base, timestamp, ext)

	return filepath.Join(dir, filename)
}

// LogApplicationStart 记录应用程序启动日志，包含启动时间和配置信息
func LogApplicationStart(version, buildTime, gitCommit string) {
	Info("Application starting", zap.String("version", version),
		zap.String("build_time", buildTime),
		zap.String("git_commit", gitCommit),
		zap.Time("start_time", time.Now()),
	)
}

// LogApplicationShutdown 记录应用程序关闭日志
func LogApplicationShutdown(reason string) {
	Info("Application shutting down",
		zap.String("reason", reason),
		zap.Time("shutdown_time", time.Now()),
	)
}
