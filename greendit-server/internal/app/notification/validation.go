// Package notification 提供通知相关的应用层服务与用例实现
// 包含Notification创建、更新等输入校验逻辑
package notification

import (
	domainnotification "greendit-server/internal/domain/notification"
	"greendit-server/internal/errx"
)

// validateNotification 校验通知输入
func validateNotification(notification *domainnotification.Notification) error {
	if notification == nil {
		return errx.NewValidationError("通知不能为空")
	}
	if err := notification.Validate(); err != nil {
		return errx.NewValidationError(err.Error())
	}
	return nil
}
