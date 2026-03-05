// Package repository 消息验证服务
// 提供敏感Content检测、Message格式验证和安全检查功能
package repository

import (
	"context"
	"fmt"
	domainmessage "greendit-server/internal/domain/message"
	"greendit-server/internal/infra/logger"
	"regexp"
	"strings"
	"unicode/utf8"

	json "github.com/bytedance/sonic"

	"go.uber.org/zap"
)

// SensitiveWord 敏感词配置
type SensitiveWord struct {
	Word     string  `json:"word"`     // 敏感词
	Category string  `json:"category"` // 类别
	Level    int     `json:"level"`    // 严重程度 (1-5)
	Weight   float64 `json:"weight"`   // 权重
}

// MessageValidator 定义消息验证能力
type MessageValidator interface {
	ValidateMessageContent(ctx context.Context, content string) error
	ValidateMessagePermissions(ctx context.Context, senderID, recipientID uint) error
}

// messageValidator 消息验证服务实现
type messageValidator struct {
	sensitiveWords      []SensitiveWord
	blacklistPatterns   []*regexp.Regexp
	urlPatterns         []*regexp.Regexp
	maxMessageLength    int
	maxMessagePerMinute int
}

// NewMessageValidator 创建消息验证服务
func NewMessageValidator() MessageValidator {
	service := &messageValidator{
		sensitiveWords:      loadSensitiveWords(),
		blacklistPatterns:   loadBlacklistPatterns(),
		urlPatterns:         loadUrlPatterns(),
		maxMessageLength:    5000, // 最大消息长度
		maxMessagePerMinute: 30,   // 每分钟最大消息数
	}

	return service
}

// ValidateMessageContent 验证消息内容（核心：敏感内容检测）
func (v *messageValidator) ValidateMessageContent(ctx context.Context, content string) error {
	// 检查敏感Content
	result, err := v.CheckSensitiveContent(ctx, content)
	if err != nil {
		return fmt.Errorf("敏感内容检测失败: %w", err)
	}

	if result.ShouldBlock {
		return fmt.Errorf("消息包含不当内容: %s", result.Reason)
	}

	return nil
}

// CheckSensitiveContent 检查敏感内容
func (v *messageValidator) CheckSensitiveContent(ctx context.Context, content string) (*domainmessage.ContentCheckResult, error) {
	result := &domainmessage.ContentCheckResult{
		IsSensitive:     false,
		Score:           0,
		FilteredContent: content,
	}

	// 转换为小写进行匹配
	lowerContent := strings.ToLower(content)

	// 检查敏感词
	for _, word := range v.sensitiveWords {
		if strings.Contains(lowerContent, strings.ToLower(word.Word)) {
			result.IsSensitive = true
			result.SensitiveWords = append(result.SensitiveWords, word.Word)
			result.Score += word.Weight

			// 设置类别（优先显示最严重的类别）
			if word.Level > 3 {
				result.Category = word.Category
			}

			// 替换敏感词
			filtered := strings.Repeat("*", utf8.RuneCountInString(word.Word))
			result.FilteredContent = strings.ReplaceAll(
				result.FilteredContent,
				word.Word,
				filtered,
			)

			logger.Logger.Warn("检测到敏感词",
				zap.String("word", word.Word),
				zap.String("category", word.Category),
				zap.Int("level", word.Level),
			)
		}
	}

	// 检查黑名单模式
	for _, pattern := range v.blacklistPatterns {
		if pattern.MatchString(content) {
			result.IsSensitive = true
			result.Score += 0.8
			result.Category = "blacklisted_pattern"
			break
		}
	}

	// 检查可疑URL
	for _, pattern := range v.urlPatterns {
		if pattern.MatchString(content) {
			result.Score += 0.3
			break
		}
	}

	// 评估是否应该阻止发送
	result.ShouldBlock = v.shouldBlockMessage(ctx, result)

	if result.ShouldBlock {
		result.Reason = v.getBlockReason(ctx, result)
	}

	return result, nil
}

// ValidateMessageFormat 验证消息格式
func (v *messageValidator) ValidateMessageFormat(ctx context.Context, content string) error {
	// 检查是否包含过多的控制字符
	controlCharCount := 0
	for _, r := range content {
		if r < 32 && r != '\n' && r != '\r' && r != '\t' {
			controlCharCount++
		}
	}

	if controlCharCount > 10 {
		return fmt.Errorf("消息包含过多非法字符")
	}

	// 检查是否全为相同字符
	if v.isRepeatingChars(ctx, content) {
		return fmt.Errorf("消息内容格式异常")
	}

	// 检查是否为垃圾Message模式
	if v.isSpamPattern(ctx, content) {
		return fmt.Errorf("消息内容疑似垃圾信息")
	}

	return nil
}

// ValidateMessagePermissions 验证消息发送权限
func (v *messageValidator) ValidateMessagePermissions(ctx context.Context, senderID, recipientID uint) error {
	// 不能给自己发Message
	if senderID == recipientID {
		return fmt.Errorf("不能给自己发送消息")
	}

	// 这里可以添加更多权限检查逻辑
	// 比如检查User是否被封禁、是否有黑名单关系等

	return nil
}

// IsSuspiciousContent 检查是否为可疑内容
func (v *messageValidator) IsSuspiciousContent(ctx context.Context, content string) bool {
	// 检查Content长度异常
	if utf8.RuneCountInString(content) > 3000 {
		return true
	}

	// 检查特殊字符比例
	specialCharCount := 0
	for _, r := range content {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == ' ' || r == '\n' || r == '\r' || r == '\t') {
			specialCharCount++
		}
	}

	if float64(specialCharCount)/float64(utf8.RuneCountInString(content)) > 0.3 {
		return true
	}

	// 检查是否包含大量数字
	digitCount := 0
	for _, r := range content {
		if r >= '0' && r <= '9' {
			digitCount++
		}
	}

	return digitCount > 50
}

// shouldBlockMessage 判断是否应该阻止消息
func (v *messageValidator) shouldBlockMessage(ctx context.Context, result *domainmessage.ContentCheckResult) bool {
	// 高敏感度Content直接阻止
	if result.Score >= 0.8 {
		return true
	}

	// 包含严重敏感词
	for _, word := range result.SensitiveWords {
		for _, sensitiveWord := range v.sensitiveWords {
			if word == sensitiveWord.Word && sensitiveWord.Level >= 4 {
				return true
			}
		}
	}

	// 敏感词数量过多
	if len(result.SensitiveWords) >= 3 {
		return true
	}

	return false
}

// getBlockReason 获取阻止原因
func (v *messageValidator) getBlockReason(ctx context.Context, result *domainmessage.ContentCheckResult) string {
	if result.Score >= 0.8 {
		return "内容敏感度过高"
	}

	if len(result.SensitiveWords) >= 3 {
		return "包含过多敏感词汇"
	}

	switch result.Category {
	case "politics":
		return "包含不当政治内容"
	case "violence":
		return "包含暴力内容"
	case "adult":
		return "包含成人内容"
	case "spam":
		return "疑似垃圾信息"
	default:
		return "内容不当"
	}
}

// isRepeatingChars 检查是否为重复字符
func (v *messageValidator) isRepeatingChars(ctx context.Context, content string) bool {
	if len(content) < 10 {
		return false
	}

	// 检查是否有超过80%的字符是同一个字符
	charCount := make(map[rune]int)
	for _, r := range content {
		if r != ' ' && r != '\n' && r != '\r' && r != '\t' {
			charCount[r]++
		}
	}

	totalChars := len(strings.TrimSpace(content))
	for _, count := range charCount {
		if float64(count)/float64(totalChars) > 0.8 {
			return true
		}
	}

	return false
}

// isSpamPattern 检查垃圾消息模式
func (v *messageValidator) isSpamPattern(ctx context.Context, content string) bool {
	// 检查是否包含联系方式模式
	phonePattern := regexp.MustCompile(`1[3-9]\d{9}`)
	if phonePattern.MatchString(content) {
		return true
	}

	// 检查是否包含大量链接
	linkPattern := regexp.MustCompile(`https?://\S+`)
	matches := linkPattern.FindAllString(content, -1)
	if len(matches) >= 3 {
		return true
	}

	// 检查是否包含营销词汇
	marketingWords := []string{
		"免费", "赚钱", "投资", "理财", "贷款", "彩票",
		"博彩", "赌博", "兼职", "代理", "加盟",
	}

	for _, word := range marketingWords {
		if strings.Contains(content, word) {
			return true
		}
	}

	return false
}

// loadSensitiveWords 加载敏感词库
func loadSensitiveWords() []SensitiveWord {
	// 这里应该从数据库或配置文件加载
	// 为了演示，这里硬编码一些敏感词
	return []SensitiveWord{
		{Word: "毒品", Category: "illegal", Level: 5, Weight: 1.0},
		{Word: "赌博", Category: "gambling", Level: 4, Weight: 0.8},
		{Word: "暴力", Category: "violence", Level: 3, Weight: 0.6},
		{Word: "色情", Category: "adult", Level: 4, Weight: 0.8},
		{Word: "诈骗", Category: "fraud", Level: 5, Weight: 1.0},
		{Word: "恐怖主义", Category: "terrorism", Level: 5, Weight: 1.0},
		// 可以添加更多敏感词
	}
}

// loadBlacklistPatterns 加载黑名单正则表达式
func loadBlacklistPatterns() []*regexp.Regexp {
	patterns := []string{
		`(?i).*\b(viagra|cialis)\b.*`,                  // 药物广告
		`(?i).*\b(casino|poker|roulette)\b.*`,          // 赌博
		`(?i).*\b(lottery|jackpot)\b.*`,                // 彩票
		`(?i).*\b(money.*transfer|wire.*transfer)\b.*`, // 汇款
	}

	var compiledPatterns []*regexp.Regexp
	for _, pattern := range patterns {
		if compiled, err := regexp.Compile(pattern); err == nil {
			compiledPatterns = append(compiledPatterns, compiled)
		}
	}

	return compiledPatterns
}

// loadUrlPatterns 加载URL检测正则表达式
func loadUrlPatterns() []*regexp.Regexp {
	patterns := []string{
		`https?://[^\s]+`,              // HTTP/HTTPS URL
		`www\.[^\s]+`,                  // www URL
		`[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`, // 域名
	}

	var compiledPatterns []*regexp.Regexp
	for _, pattern := range patterns {
		if compiled, err := regexp.Compile(pattern); err == nil {
			compiledPatterns = append(compiledPatterns, compiled)
		}
	}

	return compiledPatterns
}

// UpdateSensitiveWords 更新敏感词库
func (v *messageValidator) UpdateSensitiveWords(ctx context.Context, words []SensitiveWord) {
	v.sensitiveWords = words
	logger.Logger.Info("敏感词库已更新", zap.Int("word_count", len(words)))
}

// GetSensitiveWords 获取敏感词库
func (v *messageValidator) GetSensitiveWords(ctx context.Context) []SensitiveWord {
	return v.sensitiveWords
}

// ExportSensitiveWords 导出敏感词库到JSON
func (v *messageValidator) ExportSensitiveWords(ctx context.Context) ([]byte, error) {
	return json.MarshalIndent(v.sensitiveWords, "", "  ")
}

// ImportSensitiveWords 从JSON导入敏感词库
func (v *messageValidator) ImportSensitiveWords(ctx context.Context, data []byte) error {
	var words []SensitiveWord
	if err := json.Unmarshal(data, &words); err != nil {
		return err
	}

	v.UpdateSensitiveWords(ctx, words)
	return nil
}
