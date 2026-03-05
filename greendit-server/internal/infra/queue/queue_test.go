package queue

import (
	"greendit-server/internal/infra/config"
	"os"
	"strconv"
	"testing"
	"time"
)

func queueTestEnvOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func queueTestEnvIntOrDefault(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			return parsed
		}
	}
	return fallback
}

func rabbitMQTestConfig() *config.RabbitMQConfig {
	return &config.RabbitMQConfig{
		Host:          queueTestEnvOrDefault("TEST_RABBITMQ_HOST", "127.0.0.1"),
		Port:          queueTestEnvIntOrDefault("TEST_RABBITMQ_PORT", 5672),
		Username:      queueTestEnvOrDefault("TEST_RABBITMQ_USERNAME", "guest"),
		Password:      queueTestEnvOrDefault("TEST_RABBITMQ_PASSWORD", "guest"),
		VHost:         queueTestEnvOrDefault("TEST_RABBITMQ_VHOST", "/"),
		Enabled:       true,
		Exchange:      queueTestEnvOrDefault("TEST_RABBITMQ_EXCHANGE", "test.messages"),
		Durable:       true,
		AutoDelete:    false,
		Exclusive:     false,
		NoWait:        false,
		MaxRetries:    3,
		RetryDelay:    1,
		PrefetchCount: 1,
	}
}

// TestQueueService 测试队列服务基本功能
func TestQueueService(t *testing.T) {
	// 创建测试配置
	cfg := rabbitMQTestConfig()

	// 创建队列服务
	service := NewQueueService(cfg)

	// 测试连接（如果RabbitMQ可用）
	err := service.Connect()
	if err != nil {
		t.Skipf("跳过RabbitMQ测试，连接失败: %v", err)
		return
	}
	defer func(service QueueService) {
		err := service.Close()
		if err != nil {

		}
	}(service)

	// 测试连接状态
	if !service.IsConnected() {
		t.Error("期望连接状态为true，但得到false")
	}

	// 测试队列声明
	testQueue := "test.queue"
	err = service.DeclareQueue(testQueue)
	if err != nil {
		t.Errorf("声明队列失败: %v", err)
	}

	// 测试Message发送
	testMsg := &QueueMessage{
		ID:        "test-msg-1",
		Type:      MessageTypePrivateMessage,
		UserID:    1001,
		Content:   "测试消息",
		Priority:  5,
		CreatedAt: time.Now(),
	}

	err = service.SendMessage(testQueue, testMsg)
	if err != nil {
		t.Errorf("发送消息失败: %v", err)
	}

	// 等待Message处理
	time.Sleep(500 * time.Millisecond)

	// 测试队列信息获取
	count, err := service.GetQueueInfo(testQueue)
	if err != nil {
		t.Errorf("获取队列信息失败: %v", err)
	}

	if count == 0 {
		t.Error("期望队列中有消息，但队列为空")
	}

	// 清理测试队列
	err = service.PurgeQueue(testQueue)
	if err != nil {
		t.Errorf("清空队列失败: %v", err)
	}
}

// TestNewQueueMessage 测试消息创建函数
func TestNewQueueMessage(t *testing.T) {
	messageType := MessageTypePrivateMessage
	userID := uint(1001)
	content := "测试内容"
	data := map[string]interface{}{
		"sender": "test_user",
		"topic":  "test",
	}

	msg := NewQueueMessage(messageType, userID, content, data)

	// 验证Message字段
	if msg.Type != messageType {
		t.Errorf("期望消息类型为 %s，但得到 %s", messageType, msg.Type)
	}

	if msg.UserID != userID {
		t.Errorf("期望用户ID为 %d，但得到 %d", userID, msg.UserID)
	}

	if msg.Content != content {
		t.Errorf("期望内容为 %s，但得到 %s", content, msg.Content)
	}

	if msg.Data == nil {
		t.Error("期望数据字段不为空")
	}

	if msg.ID == "" {
		t.Error("期望消息ID不为空")
	}

	if msg.Priority != 1 {
		t.Errorf("期望默认优先级为 1，但得到 %d", msg.Priority)
	}

	if msg.Retry != 0 {
		t.Errorf("期望默认重试次数为 0，但得到 %d", msg.Retry)
	}
}

// TestGenerateMessageID 测试消息ID生成
func TestGenerateMessageID(t *testing.T) {
	id1 := GenerateMessageID()
	id2 := GenerateMessageID()

	if id1 == "" {
		t.Error("期望消息ID不为空")
	}

	if id2 == "" {
		t.Error("期望消息ID不为空")
	}

	if id1 == id2 {
		t.Error("期望生成的消息ID是唯一的")
	}
}

// BenchmarkGenerateMessageID 性能测试消息ID生成
func BenchmarkGenerateMessageID(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GenerateMessageID()
	}
}
