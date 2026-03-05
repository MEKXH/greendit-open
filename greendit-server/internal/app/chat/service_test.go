// Package chat 提供客服聊天的应用层服务
// 包含客服聊天服务相关的单元测试
package chat

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"greendit-server/internal/ai"
	"greendit-server/internal/models"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type chatUserSchema struct {
	ID                         uint `gorm:"primaryKey"`
	Username                   string
	Email                      string
	Password                   string
	Avatar                     string
	Bio                        string
	Karma                      int
	OnlineStatus               bool
	PostCount                  int
	CommentCount               int
	FollowersCount             int
	FollowingCount             int
	SubscribedCommunitiesCount int
	LastActiveAt               *time.Time
	Language                   string
	Age                        *int
	Gender                     string
	Address                    string
	Birthday                   *time.Time
	Website                    string
	Occupation                 string
	Interests                  string
	IsVerified                 bool
	SystemRole                 string
	IsBanned                   bool
	BannedUntil                *time.Time
	IsBot                      bool
	BotProvider                string
	PrivacySettings            models.PrivacySettings      `gorm:"embedded"`
	NotificationSettings       models.NotificationSettings `gorm:"embedded"`
	CreatedAt                  time.Time
	UpdatedAt                  time.Time
	DeletedAt                  gorm.DeletedAt
}

func (chatUserSchema) TableName() string {
	return "users"
}

type fakeProvider struct {
	lastChatReq *ai.ChatRequest
	chatErr     error
}

func (f *fakeProvider) GenerateReply(ctx context.Context, req *ai.GenerateRequest) (*ai.GenerateResponse, error) {
	return &ai.GenerateResponse{Content: "unused"}, nil
}

func (f *fakeProvider) Chat(ctx context.Context, req *ai.ChatRequest) (*ai.GenerateResponse, error) {
	if f.chatErr != nil {
		return nil, f.chatErr
	}
	f.lastChatReq = req
	return &ai.GenerateResponse{Content: "ok"}, nil
}

func (f *fakeProvider) Name() string {
	return "fake"
}

func (f *fakeProvider) Model() string {
	return "fake-model"
}

func newChatTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "chat_test.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&chatUserSchema{}))
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	return db
}

func TestReply_UsesFallbackPromptWhenSoulMissing(t *testing.T) {
	provider := &fakeProvider{}
	svc := NewService(provider, nil, &ai.Config{MaxTokens: 128}, nil, "bot")

	reply, err := svc.Reply(context.Background(), 1, "hello", []HistoryMessage{
		{Role: "user", Content: "history"},
	})
	require.NoError(t, err)
	require.Equal(t, "ok", reply)
	require.NotNil(t, provider.lastChatReq)
	require.Len(t, provider.lastChatReq.Messages, 3)
	require.Equal(t, "system", provider.lastChatReq.Messages[0].Role)
	require.NotEmpty(t, provider.lastChatReq.Messages[0].Content)
}

func TestReply_ReturnsErrorWhenProviderMissing(t *testing.T) {
	svc := NewService(nil, nil, &ai.Config{MaxTokens: 128}, nil, "bot")

	_, err := svc.Reply(context.Background(), 1, "hello", nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "AI provider 未初始化")
}

func TestReply_PropagatesProviderError(t *testing.T) {
	provider := &fakeProvider{chatErr: errors.New("upstream failed")}
	svc := NewService(provider, nil, &ai.Config{MaxTokens: 128}, nil, "bot")

	_, err := svc.Reply(context.Background(), 1, "hello", nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "AI 回复生成失败")
}

func TestSystemPromptAndMaxTokens(t *testing.T) {
	soul, err := ai.NewSoulFromString("  soul prompt  ")
	require.NoError(t, err)

	svc := NewService(&fakeProvider{}, soul, &ai.Config{MaxTokens: 256}, nil, "bot").(*service)
	require.Equal(t, "soul prompt", svc.systemPrompt())
	require.Equal(t, 256, svc.maxTokens())

	svcNoCfg := NewService(&fakeProvider{}, nil, nil, nil, "bot").(*service)
	require.Equal(t, defaultChatSystemPrompt, svcNoCfg.systemPrompt())
	require.Equal(t, 0, svcNoCfg.maxTokens())
}

func TestBuildChatMessagesAndNormalizeRole(t *testing.T) {
	msgs := buildChatMessages(" system ", []HistoryMessage{
		{Role: "assistant", Content: " reply "},
		{Role: "bad-role", Content: " q "},
		{Role: "assistant", Content: " "}, // empty content should be filtered
	}, " hello ")

	require.Len(t, msgs, 4)
	require.Equal(t, "system", msgs[0].Role)
	require.Equal(t, "system", msgs[0].Content)
	require.Equal(t, "assistant", msgs[1].Role)
	require.Equal(t, "reply", msgs[1].Content)
	require.Equal(t, "user", msgs[2].Role)
	require.Equal(t, "q", msgs[2].Content)
	require.Equal(t, "user", msgs[3].Role)
	require.Equal(t, "hello", msgs[3].Content)

	require.Equal(t, "assistant", normalizeHistoryRole(" assistant "))
	require.Equal(t, "user", normalizeHistoryRole("unknown"))
}

func TestEnsureBotUser_EarlyValidationErrors(t *testing.T) {
	provider := &fakeProvider{}
	dummyDB := &gorm.DB{}

	svcNoDB := NewService(provider, nil, &ai.Config{}, nil, "bot")
	_, ok := svcNoDB.(*service)
	require.True(t, ok)
	err := svcNoDB.EnsureBotUser(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "数据库未初始化")

	svcEmptyBot := NewService(provider, nil, &ai.Config{}, dummyDB, " ")
	err = svcEmptyBot.EnsureBotUser(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "客服 bot 用户名不能为空")

	svcNoProvider := NewService(nil, nil, &ai.Config{}, dummyDB, "bot")
	err = svcNoProvider.EnsureBotUser(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "AI provider 未初始化")
}

func TestGetBotUser_EarlyValidationErrors(t *testing.T) {
	svcNoDB := NewService(&fakeProvider{}, nil, &ai.Config{}, nil, "bot")
	_, err := svcNoDB.GetBotUser(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "数据库未初始化")

	svcEmptyBot := NewService(&fakeProvider{}, nil, &ai.Config{}, &gorm.DB{}, " ")
	_, err = svcEmptyBot.GetBotUser(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "客服 bot 用户名不能为空")
}

func TestEnsureBotUser_ReturnsNilWhenBotAlreadyExists(t *testing.T) {
	db := newChatTestDB(t)
	ctx := context.Background()
	existing := models.User{
		Username:    "supportBot",
		Email:       "supportbot@greendit.local",
		Password:    "",
		IsBot:       true,
		BotProvider: "existing-provider",
		SystemRole:  "bot",
	}
	require.NoError(t, db.WithContext(ctx).Create(&existing).Error)

	svc := NewService(&fakeProvider{}, nil, &ai.Config{}, db, "supportBot")
	err := svc.EnsureBotUser(ctx)
	require.NoError(t, err)

	var users []models.User
	require.NoError(t, db.WithContext(ctx).Where("username = ? AND is_bot = ?", "supportBot", true).Find(&users).Error)
	require.Len(t, users, 1)
	require.Equal(t, existing.ID, users[0].ID)
	require.Equal(t, "existing-provider", users[0].BotProvider)
}

func TestEnsureBotUser_CreatesBotWhenNotFound(t *testing.T) {
	db := newChatTestDB(t)
	ctx := context.Background()

	svc := NewService(&fakeProvider{}, nil, &ai.Config{}, db, "SupportBOT")
	err := svc.EnsureBotUser(ctx)
	require.NoError(t, err)

	var created models.User
	require.NoError(t, db.WithContext(ctx).Where("username = ? AND is_bot = ?", "SupportBOT", true).First(&created).Error)
	require.True(t, created.IsBot)
	require.Equal(t, "fake", created.BotProvider)
	require.Equal(t, "bot", created.SystemRole)
	require.Equal(t, "supportbot@greendit.local", created.Email)
	require.Contains(t, created.Bio, "客服助手")
}

func TestEnsureBotUser_QueryError(t *testing.T) {
	db := newChatTestDB(t)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	svc := NewService(&fakeProvider{}, nil, &ai.Config{}, db, "supportBot")
	err = svc.EnsureBotUser(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "查询客服 bot 用户失败")
}

func TestGetBotUser_Success(t *testing.T) {
	db := newChatTestDB(t)
	ctx := context.Background()
	seed := models.User{
		Username:    "helperBot",
		Email:       "helperbot@greendit.local",
		Password:    "",
		IsBot:       true,
		BotProvider: "fake",
		SystemRole:  "bot",
	}
	require.NoError(t, db.WithContext(ctx).Create(&seed).Error)

	svc := NewService(&fakeProvider{}, nil, &ai.Config{}, db, "helperBot")
	got, err := svc.GetBotUser(ctx)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, seed.ID, got.ID)
	require.Equal(t, "helperBot", got.Username)
	require.True(t, got.IsBot)
}

func TestGetBotUser_NotFound(t *testing.T) {
	db := newChatTestDB(t)

	svc := NewService(&fakeProvider{}, nil, &ai.Config{}, db, "missingBot")
	got, err := svc.GetBotUser(context.Background())
	require.Nil(t, got)
	require.Error(t, err)
	require.Contains(t, err.Error(), "获取客服 bot 用户失败")
}
