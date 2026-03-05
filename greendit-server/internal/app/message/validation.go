// Package message 提供私信相关的应用层服务与用例实现
// 包含Message发送、接收、Read状态管理等核心功能
package message

import (
	domainmessage "greendit-server/internal/domain/message"
	"greendit-server/internal/errx"
)

// validateMessage 校验私信输入
func validateMessage(message *domainmessage.Message) error {
	if message == nil {
		return errx.NewValidationError("消息不能为空")
	}
	if err := message.Validate(); err != nil {
		return errx.NewValidationError(err.Error())
	}
	return nil
}
