// 管理员工具：用于授予或撤销User管理员权限（命令行执行）
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/config"
	"greendit-server/internal/infra/database"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/models"

	"gorm.io/gorm"
)

// main 是管理员工具的入口函数
// 解析命令行参数，连接数据库，查找目标User并更新其系统角色（管理员/普通User）
func main() {
	var (
		username = flag.String("username", "", "目标用户名（与 -user-id 二选一）")
		userID   = flag.Uint("user-id", 0, "目标用户ID（与 -username 二选一）")
		grant    = flag.Bool("grant", false, "授予管理员权限")
		revoke   = flag.Bool("revoke", false, "撤销管理员权限")
		confirm  = flag.Bool("confirm", false, "确认执行（未指定将不会修改数据）")
	)
	flag.Parse()

	if (*username == "" && *userID == 0) || (*username != "" && *userID != 0) {
		exitWithError("必须且只能指定 -username 或 -user-id 其中一个")
	}
	if *grant == *revoke {
		exitWithError("必须且只能指定 -grant 或 -revoke 其中一个")
	}
	if !*confirm {
		exitWithError("未指定 -confirm，已取消执行")
	}

	// 使用更适合命令行的日志配置
	if err := logger.Init(&logger.LogConfig{
		Level:       "info",
		Format:      "console",
		Output:      "stdout",
		Development: true,
	}); err != nil {
		exitWithError(fmt.Sprintf("初始化日志失败: %v", err))
	}

	cfg := config.Load()
	if cfg.Database.Host == "" || cfg.Database.DBName == "" || cfg.Database.User == "" {
		exitWithError("数据库配置缺失，请检查环境变量或 .env")
	}

	db, err := database.Connect(&cfg.Database)
	if err != nil {
		exitWithError(fmt.Sprintf("连接数据库失败: %v", err))
	}

	user, err := findUser(db, *username, *userID)
	if err != nil {
		exitWithError(err.Error())
	}

	targetRole := domainuser.SystemRoleUser
	if *grant {
		targetRole = domainuser.SystemRoleAdmin
	}

	if domainuser.NormalizeSystemRole(user.SystemRole) == targetRole {
		fmt.Printf("用户已是目标状态，无需修改：id=%d username=%s system_role=%s\n", user.ID, user.Username, targetRole)
		return
	}

	if err := db.Model(&models.User{}).Where("id = ?", user.ID).Update("system_role", string(targetRole)).Error; err != nil {
		exitWithError(fmt.Sprintf("更新管理员状态失败: %v", err))
	}

	// 尝试清理User缓存（避免缓存导致权限未即时生效）
	clearUserCache(cfg, user.ID)

	fmt.Printf("系统角色已更新：id=%d username=%s system_role=%s\n", user.ID, user.Username, targetRole)
}

// findUser 根据用户名或用户ID查找用户记录
// username 和 userID 二选一，优先使用 username
func findUser(db *gorm.DB, username string, userID uint) (*models.User, error) {
	var user models.User
	var err error
	if username != "" {
		err = db.Where("username = ?", username).First(&user).Error
	} else {
		err = db.First(&user, userID).Error
	}
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %v", err)
	}
	return &user, nil
}

// clearUserCache 清除指定用户的 Redis 缓存，确保角色变更即时生效
func clearUserCache(cfg *config.Config, userID uint) {
	cacheSvc, err := cache.NewRedisCache(&cfg.Redis)
	if err != nil {
		fmt.Printf("警告: 连接 Redis 失败，无法清理缓存: %v\n", err)
		return
	}
	defer cacheSvc.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	keyBuilder := cache.NewCacheKeyBuilder("greendit")
	_ = cacheSvc.Delete(ctx, keyBuilder.GetUserProfileKey(userID))
}

// exitWithError 输出错误信息和使用帮助后以状态码 1 退出程序
func exitWithError(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	fmt.Fprintln(os.Stderr, "用法示例:")
	fmt.Fprintln(os.Stderr, "  go run ./cmd/admin -username yourname -grant -confirm")
	fmt.Fprintln(os.Stderr, "  go run ./cmd/admin -user-id 123 -revoke -confirm")
	os.Exit(1)
}
